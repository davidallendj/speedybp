package blog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/OpenCHAMI/configurator/pkg/util"
	"github.com/go-playground/assert/v2"
	"github.com/stretchr/testify/assert"
)

func TestBlog_BasicFunctions(t *testing.T) {
	var (
		id       = "test"
		rootPath = "test"
		testBlog = NewBlog(id, rootPath)
		exists   bool
		err      error
	)

	// test initializing a new blog
	err = testBlog.Init()
	if err != nil {
		t.Fatal(err)
	}

	// test saving the contents of the blog to a specified file
	err = testBlog.Save("metadata.json")
	if err != nil {
		t.Fatal(err)
	}

	exists, err = util.PathExists(testBlog.RootPath + "/metadata.json")
	if err != nil {
		t.Fatal(err)
	}

	// test whether the path already exist
	assert.Equal(t, exists, false)

	// test saving the contents of the blog to the root path
	err = testBlog.SaveAtRootPath()
	if err != nil {
		t.Fatal(err)
	}

	// test loading the contents of the blog back into memory
	err = testBlog.Load("metadata.json")
	if err != nil {
		t.Fatal(err)
	}

	// test loading the contents of the blog at the root path
	err = testBlog.LoadAtRootPath()
	if err != nil {
		t.Fatal(err)
	}

}

func TestBlog_RemoteService(t testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(http.StatusOK)
	})

	testCases := []struct {
		name           string
		token          string
		expectedStatus int
		validate       func(*testing.T, *httptest.ResponseRecorder)
	}{}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			// Create test request
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}

			// Create response recorder
			w := httptest.NewRecorder()

			// Call middleware with required scopes
			testHandler.ServeHTTP(w, req)

			// Log response for debugging
			t.Logf("Response Code: %d", w.Code)
			t.Logf("Response Body: %s", w.Body.String())

			// Validate response
			tt.validate(t, w)
		})
	}
}
