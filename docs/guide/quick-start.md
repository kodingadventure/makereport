# Quick start
<!-- {% raw %} -->

## Before you start

You need Go and [Fagus](https://github.com/nforst/fagus), the program that makes the PDF. See [Requirements](https://github.com/kodingadventure/makereport/blob/main/README.md#requirements) for versions and [PDF engine setup](./pdf-engine.md) to install Fagus. Without it the preview works, but Download PDF fails.

## Create a project

```sh
mkdir reports && cd reports
go mod init example.com/reports
go get github.com/kodingadventure/makereport
```

## Write main.go

This program serves the designer at `/designer/` and registers one data source, `orders`, with two rows.

```go
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
)

type order struct {
	ID       string  `json:"id"`
	Customer string  `json:"customer"`
	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
}

func main() {
	engine := makereport.New()
	engine.SetBasePath("/designer")

	engine.RegisterDataSource("orders", datasource.New(
		func(ctx context.Context, params map[string]interface{}) ([]order, error) {
			return []order{
				{ID: "ORD-001", Customer: "Jane Smith", Amount: 1500.00, Status: "Completed"},
				{ID: "ORD-002", Customer: "Bob Johnson", Amount: 2300.50, Status: "Pending"},
			}, nil
		},
	))

	mux := http.NewServeMux()
	mux.Handle("/designer/", engine.Handler())

	srv := &http.Server{Addr: ":3000", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
```

Mount the handler at the base path and do not wrap it in `http.StripPrefix`. Set `ReadHeaderTimeout`, but no short `WriteTimeout`: a PDF render can take a while.

## Run it

```sh
go run .
```

Open `http://localhost:3000/designer/`.

## Make your first report

1. Click `New Report`. The wizard opens.
2. Type a report name, such as `Monthly orders`. The slug fills in from the name.
3. Pick `orders` as the data source. The available fields appear below it: `amount`, `customer`, `id` and `status`.

![The new report form with the name Monthly orders, the slug monthly-orders and the orders data source selected, with its fields listed below.](./assets/create-report-wizard.png)

The screenshot comes from the example app, so the fields it lists can differ from yours.

4. Click `Create — Open Designer`. The editor opens on the `HTML Template` tab.
5. Replace the template with a small table:

   ```handlebars
   <h1>Orders</h1>
   <table>
     {{#each rows}}
       <tr>
         <td>{{id}}</td>
         <td>{{customer}}</td>
         <td>{{amount}}</td>
         <td>{{status}}</td>
       </tr>
     {{/each}}
   </table>
   ```

   The rows of your data source are available as `rows`. [Templates & Handlebars](./templates.md) explains why.
6. Open the `Preview` tab to see the rendered page, then click `Download PDF` to get the file.
7. Click `Save Report` to keep the template.

## Use Fiber instead of net/http

Fiber v3 is supported through the `fiberadapter` package. In `main.go`, change the imports to:

```go
import (
	"context"
	"log"

	"github.com/gofiber/fiber/v3"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/datasource"
	"github.com/kodingadventure/makereport/fiberadapter"
)
```

Then replace the mux and server at the end of `main` with:

```go
app := fiber.New()
fiberadapter.RegisterRoutes(app, engine)
log.Fatal(app.Listen(":3000"))
```

Run `go mod tidy` to fetch Fiber, then `go run .`. The designer is still at `http://localhost:3000/designer/`. For chi, Gin and Echo, see [Mounting on your server](./mounting.md).

## Two things to know now

- **Templates live in memory.** The default storage keeps saved reports in the process, so they are gone after a restart. Plug in your own storage with `SetStorage`; see [Programmatic usage](./go-api.md#programmatic-usage) and [Extension points](./go-api.md#extension-points).
- **There is no login.** Anyone who can reach the designer can read and change everything it can reach. Read [Security](./security.md) before you expose it.

Next: [Designer tour](./designer-tour.md)

<!-- {% endraw %} -->
