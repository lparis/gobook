// Copyright © 2010-12 Qtrac Ltd.
//
// This program or package and any associated files are licensed under the
// Apache License, Version 2.0 (the "License"); you may not use these files
// except in compliance with the License. You can get a copy of the License
// at: http://www.apache.org/licenses/LICENSE-2.0.
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// cd /Users/lzparis/Documents/workspace/github/lparis/gobook/goeg-lin/src/hello
// go run hello.go

// hello.go
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	who := "World!" // Short variable declaration is the operator :=, declares and initializes a variable in one step;
	// Go is a statically typed language, so the type of the variable is inferred from the value assigned to it
	if len(os.Args) > 1 { /* os.Args[0] is "hello" or "hello.exe" */
		who = strings.Join(os.Args[1:], " ")
	}
	fmt.Println("Hello", who)
}
