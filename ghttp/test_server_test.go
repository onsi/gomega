package ghttp_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing/iotest"

	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/ghttp/protobuf"
	"github.com/onsi/gomega/internal/gutil"
	"google.golang.org/protobuf/proto"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/ghttp"
)

var _ = Describe("TestServer", func() {
	var (
		resp *http.Response
		err  error
		s    *Server
	)

	BeforeEach(func() {
		s = NewServer()
	})

	AfterEach(func() {
		s.Close()
	})

	Describe("Resetting the server", func() {
		BeforeEach(func() {
			s.RouteToHandler("GET", "/", func(w http.ResponseWriter, req *http.Request) {})
			s.AppendHandlers(func(w http.ResponseWriter, req *http.Request) {})
			http.Get(s.URL() + "/")

			Expect(s.ReceivedRequests()).Should(HaveLen(1))
		})

		It("clears all handlers and call counts", func() {
			s.Reset()
			Expect(s.ReceivedRequests()).Should(HaveLen(0))
			Expect(func() { s.GetHandler(0) }).Should(Panic())
		})
	})

	Describe("closing client connections", func() {
		It("closes", func() {
			s.RouteToHandler("GET", "/",
				func(w http.ResponseWriter, req *http.Request) {
					io.WriteString(w, req.RemoteAddr)
				},
			)
			client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
			resp, err := client.Get(s.URL())
			Expect(err).ShouldNot(HaveOccurred())
			Expect(resp.StatusCode).Should(Equal(200))

			body, err := gutil.ReadAll(resp.Body)
			resp.Body.Close()
			Expect(err).ShouldNot(HaveOccurred())

			s.CloseClientConnections()

			resp, err = client.Get(s.URL())
			Expect(err).ShouldNot(HaveOccurred())
			Expect(resp.StatusCode).Should(Equal(200))

			body2, err := gutil.ReadAll(resp.Body)
			resp.Body.Close()
			Expect(err).ShouldNot(HaveOccurred())

			Expect(body2).ShouldNot(Equal(body))
		})
	})

	Describe("closing server multiple times", func() {
		It("should not fail", func() {
			s.Close()
			Expect(s.Close).ShouldNot(Panic())
		})
	})

	Describe("allowing unhandled requests", func() {
		It("is not permitted by default", func() {
			Expect(s.GetAllowUnhandledRequests()).To(BeFalse())
		})

		When("true", func() {
			BeforeEach(func() {
				s.SetAllowUnhandledRequests(true)
				s.SetUnhandledRequestStatusCode(http.StatusForbidden)
				resp, err = http.Get(s.URL() + "/foo")
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should allow unhandled requests and respond with the passed in status code", func() {
				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusForbidden))

				data, err := gutil.ReadAll(resp.Body)
				Expect(err).ShouldNot(HaveOccurred())
				Expect(data).Should(BeEmpty())
			})

			It("should record the requests", func() {
				Expect(s.ReceivedRequests()).Should(HaveLen(1))
				Expect(s.ReceivedRequests()[0].URL.Path).Should(Equal("/foo"))
			})
		})

		When("false", func() {
			It("should fail when attempting a request", func() {
				failures := InterceptGomegaFailures(func() {
					http.Get(s.URL() + "/foo")
				})

				Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request"))
			})
		})
	})

	Describe("Managing Handlers", func() {
		var called []string
		BeforeEach(func() {
			called = []string{}
			s.RouteToHandler("GET", "/routed", func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "r1")
			})
			s.RouteToHandler("POST", regexp.MustCompile(`/routed\d`), func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "r2")
			})
			s.AppendHandlers(func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "A")
			}, func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "B")
			})
		})

		It("should prefer routed handlers if there is a match", func() {
			http.Get(s.URL() + "/routed")
			http.Post(s.URL()+"/routed7", "application/json", nil)
			http.Get(s.URL() + "/foo")
			http.Get(s.URL() + "/routed")
			http.Post(s.URL()+"/routed9", "application/json", nil)
			http.Get(s.URL() + "/bar")

			failures := InterceptGomegaFailures(func() {
				http.Get(s.URL() + "/foo")
				http.Get(s.URL() + "/routed/not/a/match")
				http.Get(s.URL() + "/routed7")
				http.Post(s.URL()+"/routed", "application/json", nil)
			})

			Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request"))
			Expect(failures).Should(HaveLen(4))

			http.Post(s.URL()+"/routed3", "application/json", nil)

			Expect(called).Should(Equal([]string{"r1", "r2", "A", "r1", "r2", "B", "r2"}))
		})

		It("should override routed handlers when reregistered", func() {
			s.RouteToHandler("GET", "/routed", func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "r3")
			})
			s.RouteToHandler("POST", regexp.MustCompile(`/routed\d`), func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "r4")
			})

			http.Get(s.URL() + "/routed")
			http.Post(s.URL()+"/routed7", "application/json", nil)

			Expect(called).Should(Equal([]string{"r3", "r4"}))
		})

		It("should call the appended handlers, in order, as requests come in", func() {
			http.Get(s.URL() + "/foo")
			Expect(called).Should(Equal([]string{"A"}))

			http.Get(s.URL() + "/foo")
			Expect(called).Should(Equal([]string{"A", "B"}))

			failures := InterceptGomegaFailures(func() {
				http.Get(s.URL() + "/foo")
			})

			Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request"))
		})

		Describe("Overwriting an existing handler", func() {
			BeforeEach(func() {
				s.SetHandler(0, func(w http.ResponseWriter, req *http.Request) {
					called = append(called, "C")
				})
			})

			It("should override the specified handler", func() {
				http.Get(s.URL() + "/foo")
				http.Get(s.URL() + "/foo")
				Expect(called).Should(Equal([]string{"C", "B"}))
			})
		})

		Describe("Getting an existing handler", func() {
			It("should return the handler func", func() {
				s.GetHandler(1)(nil, nil)
				Expect(called).Should(Equal([]string{"B"}))
			})
		})

		Describe("Wrapping an existing handler", func() {
			BeforeEach(func() {
				s.WrapHandler(0, func(w http.ResponseWriter, req *http.Request) {
					called = append(called, "C")
				})
			})

			It("should wrap the existing handler in a new handler", func() {
				http.Get(s.URL() + "/foo")
				http.Get(s.URL() + "/foo")
				Expect(called).Should(Equal([]string{"A", "C", "B"}))
			})
		})
	})

	Describe("When a handler fails", func() {
		BeforeEach(func() {
			s.SetUnhandledRequestStatusCode(http.StatusForbidden) //just to be clear that 500s aren't coming from unhandled requests
		})

		Context("because the handler has panicked", func() {
			BeforeEach(func() {
				s.AppendHandlers(func(w http.ResponseWriter, req *http.Request) {
					panic("bam")
				})
			})

			It("should respond with a 500 and make a failing assertion", func() {
				var resp *http.Response
				var err error

				failures := InterceptGomegaFailures(func() {
					resp, err = http.Get(s.URL())
				})

				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusInternalServerError))
				Expect(failures).Should(ConsistOf(ContainSubstring("Handler Panicked")))
			})
		})

		Context("because an assertion has failed", func() {
			BeforeEach(func() {
				s.AppendHandlers(func(w http.ResponseWriter, req *http.Request) {
					// Expect(true).Should(BeFalse()) <-- would be nice to do it this way, but the test just can't be written this way

					By("We're cheating a bit here -- we're pretending to throw a Ginkgo panic which simulates a failed assertion")
					panic("defer GinkgoRecover()")
				})
			})

			It("should respond with a 500 and *not* make a failing assertion, instead relying on Ginkgo to have already been notified of the error", func() {
				resp, err := http.Get(s.URL())

				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusInternalServerError))
			})
		})
	})

	Describe("Logging to the Writer", func() {
		var buf *gbytes.Buffer
		BeforeEach(func() {
			buf = gbytes.NewBuffer()
			s.Writer = buf
			s.AppendHandlers(func(w http.ResponseWriter, req *http.Request) {})
			s.AppendHandlers(func(w http.ResponseWriter, req *http.Request) {})
		})

		It("should write to the buffer when a request comes in", func() {
			http.Get(s.URL() + "/foo")
			Expect(buf).Should(gbytes.Say("GHTTP Received Request: GET - /foo\n"))

			http.Post(s.URL()+"/bar", "", nil)
			Expect(buf).Should(gbytes.Say("GHTTP Received Request: POST - /bar\n"))
		})
	})

	Describe("Request Handlers", func() {
		Describe("naming the request in a failure message", func() {
			var failures []string

			// send sends the request and records the failures its handler reports
			send := func(method, path string, header http.Header, body string) {
				GinkgoHelper()
				req, err := http.NewRequest(method, s.URL()+path, strings.NewReader(body))
				Expect(err).ShouldNot(HaveOccurred())
				maps.Copy(req.Header, header)
				failures = InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).ShouldNot(BeEmpty())
			}

			// do is send for a handler that reports one failure
			do := func(method, path string, header http.Header, body string) {
				GinkgoHelper()
				send(method, path, header, body)
				Expect(failures).Should(HaveLen(1))
			}

			// handle calls the handler directly with a request the server would not have built
			handle := func(handler http.HandlerFunc, req *http.Request) {
				GinkgoHelper()
				failures = InterceptGomegaFailures(func() {
					handler(httptest.NewRecorder(), req)
				})
				Expect(failures).ShouldNot(BeEmpty())
			}

			It("names the request that failed, among several handlers", func() {
				s.AppendHandlers(
					VerifyRequest("GET", "/a"),
					VerifyRequest("POST", "/b", "x=1"),
					VerifyRequest("GET", "/c"),
				)
				resp, err = http.Get(s.URL() + "/a")
				Expect(err).ShouldNot(HaveOccurred())

				do("GET", "/b?x=1", nil, "")
				Expect(failures[0]).Should(Equal("GET /b?x=1: Method mismatch\nExpected\n    <string>: GET\nto equal\n    <string>: POST"))
			})

			It("names the request when the method does not match", func() {
				s.AppendHandlers(VerifyRequest("POST", "/foo"))
				do("GET", "/foo?x=1&y=2", nil, "")
				Expect(failures[0]).Should(HavePrefix("GET /foo?x=1&y=2: Method mismatch\n"))
			})

			It("names the request when the path does not match", func() {
				s.AppendHandlers(VerifyRequest("GET", "/foo"))
				do("GET", "/bar?x=1", nil, "")
				Expect(failures[0]).Should(HavePrefix("GET /bar?x=1: Path mismatch\n"))
			})

			It("names the request when the query does not match", func() {
				s.AppendHandlers(VerifyRequest("GET", "/foo", "x=1"))
				do("GET", "/foo?x=2&y=3", nil, "")
				Expect(failures[0]).Should(HavePrefix("GET /foo?x=2&y=3: RawQuery mismatch\n"))
			})

			It("shows a percent-encoded query as it was sent", func() {
				s.AppendHandlers(VerifyRequest("POST", "/foo"))
				do("GET", "/foo?q=100%25&r=a%20b", nil, "")
				Expect(failures[0]).Should(HavePrefix("GET /foo?q=100%25&r=a%20b: Method mismatch\n"))
			})

			It("shows a CONNECT request's target", func() {
				handle(VerifyRequest("GET", "/foo"), httptest.NewRequest(http.MethodConnect, "example.com:443", nil))
				Expect(failures[0]).Should(HavePrefix("CONNECT example.com:443: Method mismatch\n"))
			})

			It("shows an absolute-form request's target with its host", func() {
				handle(VerifyRequest("POST", "/abs"), httptest.NewRequest("GET", "http://other.example/abs?x=1", nil))
				Expect(failures[0]).Should(HavePrefix("GET http://other.example/abs?x=1: Method mismatch\n"))
			})

			It("names just the method for a request with no URL", func() {
				handle(VerifyHeaderKV("X-Token", "good"), &http.Request{Method: "GET", Header: http.Header{}})
				Expect(failures[0]).Should(HavePrefix("GET: Header mismatch for key: X-Token\n"))
			})

			It("falls back to the URL for a request that was not received", func() {
				req, err := http.NewRequest("GET", "http://other.example/foo?x=1", nil)
				Expect(err).ShouldNot(HaveOccurred())
				handle(VerifyHeaderKV("X-Token", "good"), req)
				Expect(failures[0]).Should(HavePrefix("GET /foo?x=1: Header mismatch for key: X-Token\n"))
			})

			It("names the request when the expected query is malformed", func() {
				s.AppendHandlers(VerifyRequest("GET", "/foo", "%zz"))
				send("GET", "/foo?x=1", nil, "")
				Expect(failures[0]).Should(HavePrefix("GET /foo?x=1: Expected RawQuery is malformed\n"))
			})

			It("names the request when the body cannot be read", func() {
				req := httptest.NewRequest("POST", "/foo?x=1", iotest.ErrReader(errors.New("boom")))
				handle(VerifyBody([]byte("some body")), req)
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: Could not read the request body\n"))
			})

			It("names the request when the protobuf cannot be unmarshalled", func() {
				s.AppendHandlers(VerifyProtoRepresenting(&protobuf.SimpleMessage{Id: proto.Int32(1)}))
				send("POST", "/foo?x=1", http.Header{"Content-Type": {"application/x-protobuf"}}, "a=b")
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: Failed to unmarshal protobuf\n"))
			})

			It("names the request when the expected protobuf is not a message", func() {
				req := httptest.NewRequest("POST", "/foo?x=1", nil)
				req.Header.Set("Content-Type", "application/x-protobuf")
				handle(VerifyProtoRepresenting(notAMessage{}), req)
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: Expected message type\n"))
			})

			It("names the request when the form cannot be parsed", func() {
				s.AppendHandlers(VerifyFormKV("a", "b"))
				do("POST", "/foo?x=1", http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}, "a=%zz")
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: Could not parse the request's form\n"))
			})

			It("names the request when there is no Authorization header", func() {
				s.AppendHandlers(VerifyBasicAuth("bob", "bassword"))
				do("GET", "/foo?x=1", nil, "")
				Expect(failures[0]).Should(HavePrefix("GET /foo?x=1: Authorization header must be specified\n"))
			})

			DescribeTable("names the request when the Authorization header is not usable Basic auth",
				func(authorization, expected string) {
					s.AppendHandlers(VerifyBasicAuth("bob", "bassword"))
					do("GET", "/foo?x=1", http.Header{"Authorization": {authorization}}, "")
					Expect(failures[0]).Should(HavePrefix(expected))
				},
				Entry("a scheme other than Basic", "Bearer abcdefgh", "GET /foo?x=1: Authorization header must use the Basic scheme\n"),
				Entry("a header shorter than the scheme", "Bas", "GET /foo?x=1: Authorization header must use the Basic scheme\n"),
				Entry("credentials that are not base64", "Basic !!!", "GET /foo?x=1: Could not decode the Authorization header\n"),
			)

			It("accepts the Basic scheme in any case", func() {
				s.AppendHandlers(VerifyBasicAuth("bob", "bassword"))
				req, err := http.NewRequest("GET", s.URL()+"/foo?x=1", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Set("Authorization", "basic "+base64.StdEncoding.EncodeToString([]byte("bob:bassword")))
				Expect(InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})).Should(BeEmpty())
			})

			It("names the request when a header does not match", func() {
				s.AppendHandlers(VerifyHeaderKV("X-Token", "good"))
				do("GET", "/foo?x=1", http.Header{"X-Token": {"bad"}}, "")
				Expect(failures[0]).Should(HavePrefix("GET /foo?x=1: Header mismatch for key: X-Token\n"))
			})

			It("names the request when the body does not match", func() {
				s.AppendHandlers(VerifyBody([]byte("some body")))
				do("POST", "/foo?x=1", nil, "wrong body")
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: Body Mismatch\n"))
			})

			It("names the request when the JSON does not match", func() {
				s.AppendHandlers(VerifyJSON(`{"a":3}`))
				do("POST", "/foo?x=1", http.Header{"Content-Type": {"application/json"}}, `{"a":4}`)
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: JSON Mismatch\n"))
			})

			It("names the request when the protobuf does not match", func() {
				s.AppendHandlers(VerifyProtoRepresenting(&protobuf.SimpleMessage{Id: proto.Int32(1), Description: proto.String("x")}))
				data, err := proto.Marshal(&protobuf.SimpleMessage{Id: proto.Int32(1), Description: proto.String("y")})
				Expect(err).ShouldNot(HaveOccurred())
				do("POST", "/foo?x=1", http.Header{"Content-Type": {"application/x-protobuf"}}, string(data))
				Expect(failures[0]).Should(HavePrefix("POST /foo?x=1: ProtoBuf Mismatch\n"))
			})

			DescribeTable("names the request for every other verifier",
				func(handler http.HandlerFunc, header http.Header, body string, expected string) {
					s.AppendHandlers(handler)
					do("POST", "/foo?x=1", header, body)
					Expect(failures[0]).Should(HavePrefix(expected))
				},
				Entry("VerifyContentType", VerifyContentType("application/json"),
					http.Header{"Content-Type": {"text/plain"}}, "", "POST /foo?x=1: Content-Type mismatch\n"),
				Entry("VerifyMimeType", VerifyMimeType("application/json"),
					http.Header{"Content-Type": {"text/plain"}}, "", "POST /foo?x=1: Mime type mismatch\n"),
				Entry("VerifyBasicAuth", VerifyBasicAuth("bob", "bassword"),
					http.Header{"Authorization": {"Basic Ym9iOm5vcGU="}}, "", "POST /foo?x=1: Authorization mismatch\n"),
				Entry("VerifyHost", VerifyHost("example.com"),
					nil, "", "POST /foo?x=1: Host mismatch\n"),
				Entry("VerifyForm", VerifyFormKV("a", "c"),
					http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}, "a=b", "POST /foo?x=1: Form mismatch for key: a\n"),
				Entry("VerifyFormFile", VerifyFormFile("upload", "data.json", "x"),
					http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}, "a=b", "POST /foo?x=1: VerifyFormFile requires a multipart/form-data request\n"),
			)
		})

		Describe("VerifyRequest", func() {
			BeforeEach(func() {
				s.AppendHandlers(VerifyRequest("GET", "/foo"))
			})

			It("should verify the method, path", func() {
				resp, err = http.Get(s.URL() + "/foo?baz=bar")
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the method, path", func() {
				failures := InterceptGomegaFailures(func() {
					http.Get(s.URL() + "/foo2")
				})
				Expect(failures).Should(HaveLen(1))
			})

			It("should verify the method, path", func() {
				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/foo", "application/json", nil)
				})
				Expect(failures).Should(HaveLen(1))
			})

			When("passed a rawQuery", func() {
				It("should also be possible to verify the rawQuery", func() {
					s.SetHandler(0, VerifyRequest("GET", "/foo", "baz=bar"))
					resp, err = http.Get(s.URL() + "/foo?baz=bar")
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should match irregardless of query parameter ordering", func() {
					s.SetHandler(0, VerifyRequest("GET", "/foo", "type=get&name=money"))
					u, _ := url.Parse(s.URL() + "/foo")
					u.RawQuery = url.Values{
						"type": []string{"get"},
						"name": []string{"money"},
					}.Encode()

					resp, err = http.Get(u.String())
					Expect(err).ShouldNot(HaveOccurred())
				})
			})

			When("passed a matcher for path", func() {
				It("should apply the matcher", func() {
					s.SetHandler(0, VerifyRequest("GET", MatchRegexp(`/foo/[a-f]*/3`)))
					resp, err = http.Get(s.URL() + "/foo/abcdefa/3")
					Expect(err).ShouldNot(HaveOccurred())
				})
			})
		})

		Describe("VerifyContentType", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("GET", "/foo"),
					VerifyContentType("application/octet-stream"),
				))
			})

			It("should verify the content type", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Set("Content-Type", "application/octet-stream")

				resp, err = http.DefaultClient.Do(req)
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the content type", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Set("Content-Type", "application/json")

				failures := InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).Should(HaveLen(1))
			})

			It("should verify the content type", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Set("Content-Type", "application/octet-stream; charset=utf-8")

				failures := InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("Verify BasicAuth", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("GET", "/foo"),
					VerifyBasicAuth("bob", "password"),
				))
			})

			It("should verify basic auth", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.SetBasicAuth("bob", "password")

				resp, err = http.DefaultClient.Do(req)
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify basic auth", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.SetBasicAuth("bob", "bassword")

				failures := InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).Should(HaveLen(1))
			})

			It("should require basic auth header", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())

				failures := InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).Should(ContainElement(ContainSubstring("Authorization header must be specified")))
			})
		})

		Describe("VerifyHeader", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("GET", "/foo"),
					VerifyHeader(http.Header{
						"accept":        []string{"jpeg", "png"},
						"cache-control": []string{"omicron"},
						"Return-Path":   []string{"hobbiton"},
					}),
				))
			})

			It("should verify the headers", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Add("Accept", "jpeg")
				req.Header.Add("Accept", "png")
				req.Header.Add("Cache-Control", "omicron")
				req.Header.Add("return-path", "hobbiton")

				resp, err = http.DefaultClient.Do(req)
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the headers", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Add("Schmaccept", "jpeg")
				req.Header.Add("Schmaccept", "png")
				req.Header.Add("Cache-Control", "omicron")
				req.Header.Add("return-path", "hobbiton")

				failures := InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("VerifyHeaderKV", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("GET", "/foo"),
					VerifyHeaderKV("accept", "jpeg", "png"),
					VerifyHeaderKV("cache-control", "omicron"),
					VerifyHeaderKV("Return-Path", "hobbiton"),
				))
			})

			It("should verify the headers", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Add("Accept", "jpeg")
				req.Header.Add("Accept", "png")
				req.Header.Add("Cache-Control", "omicron")
				req.Header.Add("return-path", "hobbiton")

				resp, err = http.DefaultClient.Do(req)
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the headers", func() {
				req, err := http.NewRequest("GET", s.URL()+"/foo", nil)
				Expect(err).ShouldNot(HaveOccurred())
				req.Header.Add("Accept", "jpeg")
				req.Header.Add("Cache-Control", "omicron")
				req.Header.Add("return-path", "hobbiton")

				failures := InterceptGomegaFailures(func() {
					http.DefaultClient.Do(req)
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("VerifyHost", func() {
			var (
				err error
				req *http.Request
			)

			BeforeEach(func() {
				req, err = http.NewRequest("GET", s.URL()+"/host", nil)
				Expect(err).ShouldNot(HaveOccurred())
			})

			When("passed a matcher for host", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("GET", "/host"),
						VerifyHost(Equal("my-host")),
					))
				})

				It("should verify the host", func() {
					req.Host = "my-host"

					resp, err = http.DefaultClient.Do(req)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should reject an invalid host", func() {
					req.Host = "not-my-host"

					failures := InterceptGomegaFailures(func() {
						http.DefaultClient.Do(req)
					})
					Expect(failures).Should(HaveLen(1))
				})
			})

			When("passed a string for host", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("GET", "/host"),
						VerifyHost("my-host"),
					))
				})

				It("should verify the host", func() {
					req.Host = "my-host"

					resp, err = http.DefaultClient.Do(req)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should reject an invalid host", func() {
					req.Host = "not-my-host"

					failures := InterceptGomegaFailures(func() {
						http.DefaultClient.Do(req)
					})
					Expect(failures).Should(HaveLen(1))
				})
			})

		})

		Describe("VerifyBody", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("POST", "/foo"),
					VerifyBody([]byte("some body")),
				))
			})

			It("should verify the body", func() {
				resp, err = http.Post(s.URL()+"/foo", "", bytes.NewReader([]byte("some body")))
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the body", func() {
				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/foo", "", bytes.NewReader([]byte("wrong body")))
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("VerifyMimeType", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyMimeType("application/json"),
				))
			})

			It("should verify the mime type in content-type header", func() {
				resp, err = http.Post(s.URL()+"/foo", "application/json; charset=utf-8", bytes.NewReader([]byte(`{}`)))
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the mime type in content-type header", func() {
				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/foo", "text/plain", bytes.NewReader([]byte(`{}`)))
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("VerifyJSON", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("POST", "/foo"),
					VerifyJSON(`{"a":3, "b":2}`),
				))
			})

			It("should verify the json body and the content type", func() {
				resp, err = http.Post(s.URL()+"/foo", "application/json", bytes.NewReader([]byte(`{"b":2, "a":3}`)))
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the json body and the content type", func() {
				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/foo", "application/json", bytes.NewReader([]byte(`{"b":2, "a":4}`)))
				})
				Expect(failures).Should(HaveLen(1))
			})

			It("should verify the json body and the content type", func() {
				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/foo", "application/not-json", bytes.NewReader([]byte(`{"b":2, "a":3}`)))
				})
				Expect(failures).Should(HaveLen(1))
			})

			It("should verify the json body and the content type", func() {
				resp, err = http.Post(s.URL()+"/foo", "application/json; charset=utf-8", bytes.NewReader([]byte(`{"b":2, "a":3}`)))
				Expect(err).ShouldNot(HaveOccurred())
			})
		})

		Describe("VerifyJSONRepresenting", func() {
			BeforeEach(func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("POST", "/foo"),
					VerifyJSONRepresenting([]int{1, 3, 5}),
				))
			})

			It("should verify the json body and the content type", func() {
				resp, err = http.Post(s.URL()+"/foo", "application/json", bytes.NewReader([]byte(`[1,3,5]`)))
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the json body and the content type", func() {
				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/foo", "application/json; charset=utf-8", bytes.NewReader([]byte(`[1,3]`)))
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("VerifyForm", func() {
			var formValues url.Values

			BeforeEach(func() {
				formValues = make(url.Values)
				formValues.Add("users", "user1")
				formValues.Add("users", "user2")
				formValues.Add("group", "users")
			})

			When("encoded in the URL", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("GET", "/foo"),
						VerifyForm(url.Values{
							"users": []string{"user1", "user2"},
							"group": []string{"users"},
						}),
					))
				})

				It("should verify form values", func() {
					resp, err = http.Get(s.URL() + "/foo?" + formValues.Encode())
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should ignore extra values", func() {
					formValues.Add("extra", "value")
					resp, err = http.Get(s.URL() + "/foo?" + formValues.Encode())
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("fail on missing values", func() {
					formValues.Del("group")
					failures := InterceptGomegaFailures(func() {
						resp, err = http.Get(s.URL() + "/foo?" + formValues.Encode())
					})
					Expect(failures).Should(HaveLen(1))
				})

				It("fail on incorrect values", func() {
					formValues.Set("group", "wheel")
					failures := InterceptGomegaFailures(func() {
						resp, err = http.Get(s.URL() + "/foo?" + formValues.Encode())
					})
					Expect(failures).Should(HaveLen(1))
				})
			})

			When("present in the body", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						VerifyForm(url.Values{
							"users": []string{"user1", "user2"},
							"group": []string{"users"},
						}),
					))
				})

				It("should verify form values", func() {
					resp, err = http.PostForm(s.URL()+"/foo", formValues)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should ignore extra values", func() {
					formValues.Add("extra", "value")
					resp, err = http.PostForm(s.URL()+"/foo", formValues)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("fail on missing values", func() {
					formValues.Del("group")
					failures := InterceptGomegaFailures(func() {
						resp, err = http.PostForm(s.URL()+"/foo", formValues)
					})
					Expect(failures).Should(HaveLen(1))
				})

				It("fail on incorrect values", func() {
					formValues.Set("group", "wheel")
					failures := InterceptGomegaFailures(func() {
						resp, err = http.PostForm(s.URL()+"/foo", formValues)
					})
					Expect(failures).Should(HaveLen(1))
				})
			})
			When("encoded as multipart/form-data", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						VerifyForm(url.Values{
							"users": []string{"user1", "user2"},
							"group": []string{"users"},
						}),
					))
				})

				It("should verify form values", func() {
					resp, err = postMultipart(s.URL()+"/foo", formValues, nil)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should ignore extra values and uploaded files", func() {
					formValues.Add("extra", "value")
					resp, err = postMultipart(s.URL()+"/foo", formValues, []upload{{"file", "a.txt", "hi"}})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("fail on incorrect values", func() {
					formValues.Set("group", "wheel")
					failures := InterceptGomegaFailures(func() {
						resp, err = postMultipart(s.URL()+"/foo", formValues, nil)
					})
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(HavePrefix("POST /foo: Form mismatch for key: group\n"))
				})
			})
		})

		Describe("VerifyFormKV", func() {
			When("encoded in the URL", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("GET", "/foo"),
						VerifyFormKV("users", "user1", "user2"),
					))
				})

				It("verifies the form value", func() {
					resp, err = http.Get(s.URL() + "/foo?users=user1&users=user2")
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("verifies the form value", func() {
					failures := InterceptGomegaFailures(func() {
						resp, err = http.Get(s.URL() + "/foo?users=user1")
					})
					Expect(failures).Should(HaveLen(1))
				})
			})

			When("present in the body", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						VerifyFormKV("users", "user1", "user2"),
					))
				})

				It("verifies the form value", func() {
					resp, err = http.PostForm(s.URL()+"/foo", url.Values{"users": []string{"user1", "user2"}})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("verifies the form value", func() {
					failures := InterceptGomegaFailures(func() {
						resp, err = http.PostForm(s.URL()+"/foo", url.Values{"users": []string{"user1"}})
					})
					Expect(failures).Should(HaveLen(1))
				})
			})
			When("encoded as multipart/form-data", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						VerifyFormKV("users", "user1", "user2"),
					))
				})

				It("verifies the form value", func() {
					resp, err = postMultipart(s.URL()+"/foo", url.Values{"users": []string{"user1", "user2"}}, nil)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("fails on mismatched values", func() {
					failures := InterceptGomegaFailures(func() {
						resp, err = postMultipart(s.URL()+"/foo", url.Values{"users": []string{"user1"}}, nil)
					})
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(HavePrefix("POST /foo: Form mismatch for key: users\n"))
				})
			})
		})

		Describe("VerifyFormFile", func() {
			post := func(files ...upload) {
				resp, err = postMultipart(s.URL()+"/foo", url.Values{"title": []string{"report"}}, files)
			}

			When("a single file is uploaded", func() {
				It("verifies a string filename and string contents", func() {
					s.AppendHandlers(VerifyFormFile("upload", "data.json", `{"a":1}`))
					post(upload{"upload", "data.json", `{"a":1}`})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("verifies []byte contents", func() {
					s.AppendHandlers(VerifyFormFile("upload", "blob.bin", []byte{0, 1, 2, 255}))
					post(upload{"upload", "blob.bin", string([]byte{0, 1, 2, 255})})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("verifies matchers for filename and contents", func() {
					s.AppendHandlers(VerifyFormFile("upload", HaveSuffix(".txt"), ContainSubstring("world")))
					post(upload{"upload", "notes.txt", "hello world"})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("passes file contents as a string so MatchJSON works", func() {
					s.AppendHandlers(VerifyFormFile("upload", "data.json", MatchJSON(`{"a": 1, "b": [2]}`)))
					post(upload{"upload", "data.json", `{"b":[2],"a":1}`})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("fails on the wrong filename", func() {
					s.AppendHandlers(VerifyFormFile("upload", "data.json", "x"))
					failures := InterceptGomegaFailures(func() { post(upload{"upload", "other.json", "x"}) })
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(HavePrefix(`POST /foo: Form file "upload" filename`))
					Expect(failures[0]).Should(ContainSubstring("other.json"))
					Expect(failures[0]).ShouldNot(ContainSubstring("contents"))
				})

				It("fails on the wrong contents", func() {
					s.AppendHandlers(VerifyFormFile("upload", "data.json", "expected"))
					failures := InterceptGomegaFailures(func() { post(upload{"upload", "data.json", "actual"}) })
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(HavePrefix(`POST /foo: Form file "upload" contents`))
					Expect(failures[0]).Should(ContainSubstring("actual"))
				})

				It("fails when a contents matcher does not match", func() {
					s.AppendHandlers(VerifyFormFile("upload", "data.json", ContainSubstring("needle")))
					failures := InterceptGomegaFailures(func() { post(upload{"upload", "data.json", "haystack"}) })
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(ContainSubstring(`Form file "upload" contents`))
				})

				It("fails when the key has no file", func() {
					s.AppendHandlers(VerifyFormFile("upload", "data.json", "x"))
					failures := InterceptGomegaFailures(func() { post(upload{"other", "data.json", "x"}) })
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(HavePrefix(`POST /foo: Form has no file for key "upload"`))
				})
			})

			When("several files share a key", func() {
				It("passes if any one file satisfies both filename and contents", func() {
					s.AppendHandlers(VerifyFormFile("docs", "b.txt", "bee"))
					post(upload{"docs", "a.txt", "ay"}, upload{"docs", "b.txt", "bee"}, upload{"docs", "c.txt", "see"})
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("fails, listing the filenames, if no file satisfies both", func() {
					s.AppendHandlers(VerifyFormFile("docs", "b.txt", "bee"))
					failures := InterceptGomegaFailures(func() {
						post(upload{"docs", "a.txt", "bee"}, upload{"docs", "b.txt", "wrong"})
					})
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(ContainSubstring(`No file under form key "docs" with a matching filename has matching contents`))
					Expect(failures[0]).Should(ContainSubstring(`["a.txt" "b.txt"]`))
					Expect(failures[0]).Should(ContainSubstring("<string>: bee"))
				})

				It("fails when no filename matches", func() {
					s.AppendHandlers(VerifyFormFile("docs", "z.txt", "bee"))
					failures := InterceptGomegaFailures(func() {
						post(upload{"docs", "a.txt", "bee"}, upload{"docs", "b.txt", "bee"})
					})
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(ContainSubstring(`No file under form key "docs" has a matching filename`))
					Expect(failures[0]).Should(ContainSubstring("<string>: z.txt"))
				})

				It("surfaces matcher errors when nothing matched", func() {
					s.AppendHandlers(VerifyFormFile("docs", ContainSubstring(".json"), MatchJSON(`{}`)))
					failures := InterceptGomegaFailures(func() {
						post(upload{"docs", "a.json", "not json"}, upload{"docs", "b.json", "also not"})
					})
					Expect(failures).Should(HaveLen(1))
					Expect(failures[0]).Should(ContainSubstring("should be valid JSON, but it is not"))
				})
			})

			It("fails on a request that is not multipart", func() {
				s.AppendHandlers(VerifyFormFile("upload", "data.json", "x"))
				failures := InterceptGomegaFailures(func() {
					resp, err = http.PostForm(s.URL()+"/foo", url.Values{"upload": []string{"x"}})
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("requires a multipart/form-data request"))
				Expect(failures[0]).Should(ContainSubstring("application/x-www-form-urlencoded"))
			})

			It("fails at construction on a nil filename or contents", func() {
				failures := InterceptGomegaFailures(func() { VerifyFormFile("upload", nil, "x") })
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("VerifyFormFile filename must be a string, a Gomega matcher"))
				failures = InterceptGomegaFailures(func() { VerifyFormFile("upload", "x", nil) })
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("VerifyFormFile contents must be a string, a Gomega matcher"))
			})

			It("reports an unparseable multipart request exactly once", func() {
				s.AppendHandlers(VerifyFormFile("upload", "data.json", "x"))
				failures := InterceptGomegaFailures(func() {
					resp, err = http.Post(s.URL()+"/foo", "multipart/form-data", strings.NewReader("junk"))
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("Could not parse the request's form"))
			})

			It("reports through a custom Gomega without a second panic failure", func() {
				var messages []string
				g := NewGomega(func(message string, _ ...int) { messages = append(messages, message) })
				s.AppendHandlers(NewGHTTPWithGomega(g).VerifyFormFile("upload", "data.json", "x"))
				failures := InterceptGomegaFailures(func() {
					resp, err = http.Post(s.URL()+"/foo", "multipart/form-data", strings.NewReader("junk"))
				})
				Expect(failures).Should(BeEmpty())
				Expect(messages).Should(HaveLen(1))
				Expect(messages[0]).Should(ContainSubstring("Could not parse the request's form"))
			})

			It("consumes the body, so a later VerifyBody does not see it", func() {
				s.AppendHandlers(CombineHandlers(
					VerifyFormKV("title", "report"),
					VerifyBody([]byte("anything")),
				))
				failures := InterceptGomegaFailures(func() { post() })
				Expect(failures).Should(HaveLen(1))
			})

			It("works alongside VerifyForm and VerifyFormKV in one CombineHandlers", func() {
				s.AppendHandlers(CombineHandlers(
					VerifyRequest("POST", "/foo"),
					VerifyForm(url.Values{"title": []string{"report"}}),
					VerifyFormKV("title", "report"),
					VerifyFormFile("upload", "data.json", MatchJSON(`{"a":1}`)),
					VerifyFormFile("upload", HaveSuffix(".json"), ContainSubstring(`"a"`)),
				))
				post(upload{"upload", "data.json", `{"a":1}`})
				Expect(err).ShouldNot(HaveOccurred())
			})
		})

		Describe("VerifyProtoRepresenting", func() {
			var message *protobuf.SimpleMessage

			BeforeEach(func() {
				message = new(protobuf.SimpleMessage)
				message.Description = proto.String("A description")
				message.Id = proto.Int32(0)

				s.AppendHandlers(CombineHandlers(
					VerifyRequest("POST", "/proto"),
					VerifyProtoRepresenting(message),
				))
			})

			It("verifies the proto body and the content type", func() {
				serialized, err := proto.Marshal(message)
				Expect(err).ShouldNot(HaveOccurred())

				resp, err = http.Post(s.URL()+"/proto", "application/x-protobuf", bytes.NewReader(serialized))
				Expect(err).ShouldNot(HaveOccurred())
			})

			It("should verify the proto body and the content type", func() {
				serialized, err := proto.Marshal(&protobuf.SimpleMessage{
					Description: proto.String("A description"),
					Id:          proto.Int32(0),
					Metadata:    proto.String("some metadata"),
				})
				Expect(err).ShouldNot(HaveOccurred())

				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/proto", "application/x-protobuf", bytes.NewReader(serialized))
				})
				Expect(failures).Should(HaveLen(1))
			})

			It("should verify the proto body and the content type", func() {
				serialized, err := proto.Marshal(message)
				Expect(err).ShouldNot(HaveOccurred())

				failures := InterceptGomegaFailures(func() {
					http.Post(s.URL()+"/proto", "application/not-x-protobuf", bytes.NewReader(serialized))
				})
				Expect(failures).Should(HaveLen(1))
			})
		})

		Describe("RespondWith", func() {
			Context("without headers", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWith(http.StatusCreated, "sweet"),
					), CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWith(http.StatusOK, []byte("sour")),
					))
				})

				It("should return the response", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.StatusCode).Should(Equal(http.StatusCreated))

					body, err := gutil.ReadAll(resp.Body)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(body).Should(Equal([]byte("sweet")))

					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.StatusCode).Should(Equal(http.StatusOK))

					body, err = gutil.ReadAll(resp.Body)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(body).Should(Equal([]byte("sour")))
				})
			})

			Context("with headers", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWith(http.StatusCreated, "sweet", http.Header{"X-Custom-Header": []string{"my header"}}),
					))
				})

				It("should return the headers too", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.StatusCode).Should(Equal(http.StatusCreated))
					Expect(gutil.ReadAll(resp.Body)).Should(Equal([]byte("sweet")))
					Expect(resp.Header.Get("X-Custom-Header")).Should(Equal("my header"))
				})
			})
		})

		Describe("RespondWithPtr", func() {
			var code int
			var byteBody []byte
			var stringBody string
			BeforeEach(func() {
				code = http.StatusOK
				byteBody = []byte("sweet")
				stringBody = "sour"

				s.AppendHandlers(CombineHandlers(
					VerifyRequest("POST", "/foo"),
					RespondWithPtr(&code, &byteBody),
				), CombineHandlers(
					VerifyRequest("POST", "/foo"),
					RespondWithPtr(&code, &stringBody),
				))
			})

			It("should return the response", func() {
				code = http.StatusCreated
				byteBody = []byte("tasty")
				stringBody = "treat"

				resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
				Expect(err).ShouldNot(HaveOccurred())

				Expect(resp.StatusCode).Should(Equal(http.StatusCreated))

				body, err := gutil.ReadAll(resp.Body)
				Expect(err).ShouldNot(HaveOccurred())
				Expect(body).Should(Equal([]byte("tasty")))

				resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
				Expect(err).ShouldNot(HaveOccurred())

				Expect(resp.StatusCode).Should(Equal(http.StatusCreated))

				body, err = gutil.ReadAll(resp.Body)
				Expect(err).ShouldNot(HaveOccurred())
				Expect(body).Should(Equal([]byte("treat")))
			})

			When("passed a nil body", func() {
				BeforeEach(func() {
					s.SetHandler(0, CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWithPtr(&code, nil),
					))
				})

				It("should return an empty body and not explode", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)

					Expect(err).ShouldNot(HaveOccurred())
					Expect(resp.StatusCode).Should(Equal(http.StatusOK))
					body, err := gutil.ReadAll(resp.Body)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(body).Should(BeEmpty())

					Expect(s.ReceivedRequests()).Should(HaveLen(1))
				})
			})
		})

		Describe("RespondWithJSON", func() {
			When("no optional headers are set", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWithJSONEncoded(http.StatusCreated, []int{1, 2, 3}),
					))
				})

				It("should return the response", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.StatusCode).Should(Equal(http.StatusCreated))

					body, err := gutil.ReadAll(resp.Body)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(body).Should(MatchJSON("[1,2,3]"))
				})

				It("should set the Content-Type header to application/json", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Content-Type"]).Should(Equal([]string{"application/json"}))
				})
			})

			When("optional headers are set", func() {
				var headers http.Header
				BeforeEach(func() {
					headers = http.Header{"Stuff": []string{"things"}}
				})

				JustBeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWithJSONEncoded(http.StatusCreated, []int{1, 2, 3}, headers),
					))
				})

				It("should preserve those headers", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Stuff"]).Should(Equal([]string{"things"}))
				})

				It("should set the Content-Type header to application/json", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Content-Type"]).Should(Equal([]string{"application/json"}))
				})

				When("setting the Content-Type explicitly", func() {
					BeforeEach(func() {
						headers["Content-Type"] = []string{"not-json"}
					})

					It("should use the Content-Type header that was explicitly set", func() {
						resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
						Expect(err).ShouldNot(HaveOccurred())

						Expect(resp.Header["Content-Type"]).Should(Equal([]string{"not-json"}))
					})
				})
			})
		})

		Describe("RespondWithJSONPtr", func() {
			type testObject struct {
				Key   string
				Value string
			}

			var code int
			var object testObject

			When("no optional headers are set", func() {
				BeforeEach(func() {
					code = http.StatusOK
					object = testObject{}
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWithJSONEncodedPtr(&code, &object),
					))
				})

				It("should return the response", func() {
					code = http.StatusCreated
					object = testObject{
						Key:   "Jim",
						Value: "Codes",
					}
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.StatusCode).Should(Equal(http.StatusCreated))

					body, err := gutil.ReadAll(resp.Body)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(body).Should(MatchJSON(`{"Key": "Jim", "Value": "Codes"}`))
				})

				It("should set the Content-Type header to application/json", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Content-Type"]).Should(Equal([]string{"application/json"}))
				})
			})

			When("optional headers are set", func() {
				var headers http.Header
				BeforeEach(func() {
					headers = http.Header{"Stuff": []string{"things"}}
				})

				JustBeforeEach(func() {
					code = http.StatusOK
					object = testObject{}
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/foo"),
						RespondWithJSONEncodedPtr(&code, &object, headers),
					))
				})

				It("should preserve those headers", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Stuff"]).Should(Equal([]string{"things"}))
				})

				It("should set the Content-Type header to application/json", func() {
					resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Content-Type"]).Should(Equal([]string{"application/json"}))
				})

				When("setting the Content-Type explicitly", func() {
					BeforeEach(func() {
						headers["Content-Type"] = []string{"not-json"}
					})

					It("should use the Content-Type header that was explicitly set", func() {
						resp, err = http.Post(s.URL()+"/foo", "application/json", nil)
						Expect(err).ShouldNot(HaveOccurred())

						Expect(resp.Header["Content-Type"]).Should(Equal([]string{"not-json"}))
					})
				})
			})
		})

		Describe("RespondWithProto", func() {
			var message *protobuf.SimpleMessage

			BeforeEach(func() {
				message = new(protobuf.SimpleMessage)
				message.Description = proto.String("A description")
				message.Id = proto.Int32(99)
			})

			When("no optional headers are set", func() {
				BeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/proto"),
						RespondWithProto(http.StatusCreated, message),
					))
				})

				It("should return the response", func() {
					resp, err = http.Post(s.URL()+"/proto", "application/x-protobuf", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.StatusCode).Should(Equal(http.StatusCreated))

					var received protobuf.SimpleMessage
					body, err := gutil.ReadAll(resp.Body)
					Expect(err).ShouldNot(HaveOccurred())
					err = proto.Unmarshal(body, &received)
					Expect(err).ShouldNot(HaveOccurred())
				})

				It("should set the Content-Type header to application/x-protobuf", func() {
					resp, err = http.Post(s.URL()+"/proto", "application/x-protobuf", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Content-Type"]).Should(Equal([]string{"application/x-protobuf"}))
				})
			})

			When("optional headers are set", func() {
				var headers http.Header
				BeforeEach(func() {
					headers = http.Header{"Stuff": []string{"things"}}
				})

				JustBeforeEach(func() {
					s.AppendHandlers(CombineHandlers(
						VerifyRequest("POST", "/proto"),
						RespondWithProto(http.StatusCreated, message, headers),
					))
				})

				It("should preserve those headers", func() {
					resp, err = http.Post(s.URL()+"/proto", "application/x-protobuf", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Stuff"]).Should(Equal([]string{"things"}))
				})

				It("should set the Content-Type header to application/x-protobuf", func() {
					resp, err = http.Post(s.URL()+"/proto", "application/x-protobuf", nil)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(resp.Header["Content-Type"]).Should(Equal([]string{"application/x-protobuf"}))
				})

				When("setting the Content-Type explicitly", func() {
					BeforeEach(func() {
						headers["Content-Type"] = []string{"not-x-protobuf"}
					})

					It("should use the Content-Type header that was explicitly set", func() {
						resp, err = http.Post(s.URL()+"/proto", "application/x-protobuf", nil)
						Expect(err).ShouldNot(HaveOccurred())

						Expect(resp.Header["Content-Type"]).Should(Equal([]string{"not-x-protobuf"}))
					})
				})
			})
		})
	})

	Describe("RoundTripper", func() {
		var called []string
		BeforeEach(func() {
			called = []string{}
			s.RouteToHandler("GET", "/routed", func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "get")
			})
			s.RouteToHandler("POST", "/routed", func(w http.ResponseWriter, req *http.Request) {
				called = append(called, "post")
			})
		})

		It("should send http traffic to test server with default transport", func() {
			client := http.Client{Transport: s.RoundTripper(nil)}
			client.Get("http://example.com/routed")
			client.Post("http://example.com/routed", "application/json", nil)
			client.Get("http://foo.bar/routed")
			client.Post("http://foo.bar/routed", "application/json", nil)
			Expect(called).Should(Equal([]string{"get", "post", "get", "post"}))
		})

		It("should send https traffic to test server with default transport", func() {
			client := http.Client{Transport: s.RoundTripper(nil)}
			client.Get("https://example.com/routed")
			client.Post("https://example.com/routed", "application/json", nil)
			client.Get("https://foo.bar/routed")
			client.Post("https://foo.bar/routed", "application/json", nil)
			Expect(called).Should(Equal([]string{"get", "post", "get", "post"}))
		})

		It("should send http traffic to test server with default transport", func() {
			transport := http.Transport{}
			client := http.Client{Transport: s.RoundTripper(&transport)}
			client.Get("http://example.com/routed")
			client.Post("http://example.com/routed", "application/json", nil)
			client.Get("http://foo.bar/routed")
			client.Post("http://foo.bar/routed", "application/json", nil)
			Expect(called).Should(Equal([]string{"get", "post", "get", "post"}))
		})

		It("should send http traffic to test server with default transport", func() {
			transport := http.Transport{}
			client := http.Client{Transport: s.RoundTripper(&transport)}
			client.Get("https://example.com/routed")
			client.Post("https://example.com/routed", "application/json", nil)
			client.Get("https://foo.bar/routed")
			client.Post("https://foo.bar/routed", "application/json", nil)
			Expect(called).Should(Equal([]string{"get", "post", "get", "post"}))
		})

		It("should not change the path of the request", func() {
			client := http.Client{Transport: s.RoundTripper(nil)}
			client.Get("https://example.com/routed")
			Expect(called).Should(Equal([]string{"get"}))
			Expect(s.ReceivedRequests()).Should(HaveLen(1))
			Expect(s.ReceivedRequests()[0].URL.Path).Should(Equal("/routed"))
		})
	})

	Describe("the headers given to the handlers that set a Content-Type", func() {
		It("are not changed, so other handlers can use them too", func() {
			headers := http.Header{"X-Request-Id": []string{"17"}}
			statusCode, object := http.StatusOK, any("ptr")
			message := &protobuf.SimpleMessage{Description: proto.String("A description"), Id: proto.Int32(0)}
			s.RouteToHandler("GET", "/json", RespondWithJSONEncoded(http.StatusOK, "json", headers))
			s.RouteToHandler("GET", "/ptr", RespondWithJSONEncodedPtr(&statusCode, &object, headers))
			s.RouteToHandler("GET", "/proto", RespondWithProto(http.StatusOK, message, headers))
			s.RouteToHandler("GET", "/plain", RespondWith(http.StatusOK, "plain", headers))

			for path, contentType := range map[string]string{
				"/json":  "application/json",
				"/ptr":   "application/json",
				"/proto": "application/x-protobuf",
				"/plain": "text/plain; charset=utf-8",
			} {
				resp, err = http.Get(s.URL() + path)
				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.Header.Get("Content-Type")).Should(Equal(contentType), path)
				Expect(resp.Header.Get("X-Request-Id")).Should(Equal("17"), path)
			}
			Expect(headers).Should(Equal(http.Header{"X-Request-Id": []string{"17"}}))
		})

		It("can be changed after the handler is made", func() {
			headers := http.Header{}
			s.AppendHandlers(RespondWithJSONEncoded(http.StatusOK, "json", headers))
			headers.Set("X-Request-Id", "17")

			resp, err = http.Get(s.URL())
			Expect(err).ShouldNot(HaveOccurred())
			Expect(resp.Header.Get("X-Request-Id")).Should(Equal("17"))
			Expect(resp.Header.Get("Content-Type")).Should(Equal("application/json"))
		})

		It("can be nil", func() {
			s.AppendHandlers(RespondWithJSONEncoded(http.StatusOK, "json", nil))
			resp, err = http.Get(s.URL())
			Expect(err).ShouldNot(HaveOccurred())
			Expect(resp.Header.Get("Content-Type")).Should(Equal("application/json"))
		})
	})

	Describe("OrderedHandlers", func() {
		Context("with routed endpoints", func() {
			It("reproduces issue 742 by responding with sub-handlers in order across successive calls", func() {
				s.RouteToHandler("GET", "/foo/bar", OrderedHandlers(
					RespondWithJSONEncoded(http.StatusOK, map[string]int{"data": 1}),
					RespondWithJSONEncoded(http.StatusOK, map[string]int{"data": 2}),
				))
				s.RouteToHandler("GET", "/baz/bax", OrderedHandlers(
					RespondWithJSONEncoded(http.StatusOK, map[string]int{"data2": 3}),
					RespondWithJSONEncoded(http.StatusOK, map[string]int{"data2": 4}),
				))

				resp, err = http.Get(s.URL() + "/foo/bar")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusOK))
				Expect(gutil.ReadAll(resp.Body)).Should(MatchJSON(`{"data": 1}`))

				resp, err = http.Get(s.URL() + "/baz/bax")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusOK))
				Expect(gutil.ReadAll(resp.Body)).Should(MatchJSON(`{"data2": 3}`))

				resp, err = http.Get(s.URL() + "/foo/bar")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusOK))
				Expect(gutil.ReadAll(resp.Body)).Should(MatchJSON(`{"data": 2}`))

				resp, err = http.Get(s.URL() + "/baz/bax")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(resp.StatusCode).Should(Equal(http.StatusOK))
				Expect(gutil.ReadAll(resp.Body)).Should(MatchJSON(`{"data2": 4}`))
			})

			It("executes combined handlers sequentially", func() {
				s.RouteToHandler("GET", "/steps", OrderedHandlers(
					CombineHandlers(
						VerifyHeaderKV("X-Step", "1"),
						RespondWith(http.StatusOK, "step-one"),
					),
					CombineHandlers(
						VerifyHeaderKV("X-Step", "2"),
						RespondWith(http.StatusAccepted, "step-two"),
					),
				))

				req1, reqErr := http.NewRequest("GET", s.URL()+"/steps", nil)
				Expect(reqErr).ShouldNot(HaveOccurred())
				req1.Header.Set("X-Step", "1")
				resp1, doErr := http.DefaultClient.Do(req1)
				Expect(doErr).ShouldNot(HaveOccurred())
				Expect(resp1.StatusCode).Should(Equal(http.StatusOK))
				Expect(gutil.ReadAll(resp1.Body)).Should(Equal([]byte("step-one")))

				req2, reqErr := http.NewRequest("GET", s.URL()+"/steps", nil)
				Expect(reqErr).ShouldNot(HaveOccurred())
				req2.Header.Set("X-Step", "2")
				resp2, doErr := http.DefaultClient.Do(req2)
				Expect(doErr).ShouldNot(HaveOccurred())
				Expect(resp2.StatusCode).Should(Equal(http.StatusAccepted))
				Expect(gutil.ReadAll(resp2.Body)).Should(Equal([]byte("step-two")))
			})

			It("fails with an unhandled request assertion when exhausted", func() {
				s.RouteToHandler("GET", "/exhaust", OrderedHandlers(
					RespondWith(http.StatusOK, "only-one"),
				))

				resp, err = http.Get(s.URL() + "/exhaust")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(gutil.ReadAll(resp.Body)).Should(Equal([]byte("only-one")))

				failures := InterceptGomegaFailures(func() {
					http.Get(s.URL() + "/exhaust")
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request: all 1 OrderedHandlers already used"))

				failures = InterceptGomegaFailures(func() {
					http.Get(s.URL() + "/exhaust")
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request: all 1 OrderedHandlers already used"))
			})

			It("fails immediately when initialized with zero handlers", func() {
				s.RouteToHandler("GET", "/empty", OrderedHandlers())

				failures := InterceptGomegaFailures(func() {
					http.Get(s.URL() + "/empty")
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request: all 0 OrderedHandlers already used"))
			})

			It("still fails when exhausted even if unhandled requests are allowed", func() {
				s.SetAllowUnhandledRequests(true)
				s.RouteToHandler("GET", "/exhaust", OrderedHandlers(
					RespondWith(http.StatusOK, "only-one"),
				))

				resp, err = http.Get(s.URL() + "/exhaust")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(gutil.ReadAll(resp.Body)).Should(Equal([]byte("only-one")))

				failures := InterceptGomegaFailures(func() {
					http.Get(s.URL() + "/exhaust")
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request: all 1 OrderedHandlers already used"))
			})

			It("handles concurrent requests safely without data races", func() {
				const total = 50
				handlers := make([]http.HandlerFunc, total)
				for i := 0; i < total; i++ {
					val := fmt.Sprintf("%d", i)
					handlers[i] = RespondWith(http.StatusOK, val)
				}

				s.RouteToHandler("GET", "/concurrent", OrderedHandlers(handlers...))

				results := make(chan string, total)
				var wg sync.WaitGroup
				for i := 0; i < total; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						r, getErr := http.Get(s.URL() + "/concurrent")
						if getErr != nil {
							return
						}
						body, _ := gutil.ReadAll(r.Body)
						r.Body.Close()
						results <- string(body)
					}()
				}

				wg.Wait()
				close(results)

				expectedValues := make([]any, total)
				for i := 0; i < total; i++ {
					expectedValues[i] = fmt.Sprintf("%d", i)
				}

				var receivedValues []string
				for v := range results {
					receivedValues = append(receivedValues, v)
				}

				Expect(receivedValues).Should(ConsistOf(expectedValues...))
			})
		})

		Context("invoking handler directly", func() {
			It("serves direct calls in order and fails once exhausted", func() {
				handler := OrderedHandlers(
					func(w http.ResponseWriter, req *http.Request) {
						w.WriteHeader(http.StatusOK)
						w.Write([]byte("direct"))
					},
				)

				rec := httptest.NewRecorder()
				handler(rec, httptest.NewRequest("GET", "/direct", nil))
				Expect(rec.Code).Should(Equal(http.StatusOK))
				Expect(rec.Body.String()).Should(Equal("direct"))

				failures := InterceptGomegaFailures(func() {
					handler(httptest.NewRecorder(), httptest.NewRequest("GET", "/direct", nil))
				})
				Expect(failures).Should(HaveLen(1))
				Expect(failures[0]).Should(ContainSubstring("Received Unhandled Request: all 1 OrderedHandlers already used"))
			})

			It("routes assertions through custom Gomega instance", func() {
				customGomega := NewGomega(func(message string, callerSkip ...int) {
					panic("custom-gomega: " + message)
				})
				customGHTTP := NewGHTTPWithGomega(customGomega)
				handler := customGHTTP.OrderedHandlers()

				Expect(func() {
					handler(httptest.NewRecorder(), httptest.NewRequest("GET", "/direct", nil))
				}).Should(PanicWith(ContainSubstring("custom-gomega: Received Unhandled Request: all 0 OrderedHandlers already used")))
			})
		})
	})
})

// notAMessage satisfies protoiface.MessageV1, but it is not a pointer to a message type, so VerifyProtoRepresenting
// cannot build a value to unmarshal into
type notAMessage map[string]string

func (notAMessage) Reset()         {}
func (notAMessage) String() string { return "" }
func (notAMessage) ProtoMessage()  {}

type upload struct{ field, filename, contents string }

func postMultipart(endpoint string, values url.Values, files []upload) (*http.Response, error) {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	for key, vals := range values {
		for _, val := range vals {
			Expect(w.WriteField(key, val)).To(Succeed())
		}
	}
	for _, f := range files {
		part, err := w.CreateFormFile(f.field, f.filename)
		Expect(err).NotTo(HaveOccurred())
		_, err = part.Write([]byte(f.contents))
		Expect(err).NotTo(HaveOccurred())
	}
	Expect(w.Close()).To(Succeed())
	return http.Post(endpoint, w.FormDataContentType(), body)
}
