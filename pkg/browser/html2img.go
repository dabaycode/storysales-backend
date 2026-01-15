package browser

import (
	"context"
	"errors"
	"fmt"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/tdewolff/minify"
	"github.com/tdewolff/minify/css"
	"github.com/tdewolff/minify/html"
	"github.com/tdewolff/minify/svg"
	"sync"
	"time"
)

type Html2Image struct {
	Head   string `json:"head"`
	Body   string `json:"body"   binding:"required"`
	Css    string `json:"css"`
	Js     string `json:"js"`
	Height int64  `json:"height" binding:"required"`
	Width  int64  `json:"width"  binding:"required"`
}

var errInvalidFormat = errors.New("invalid format")

func HtmlToImg(ctx context.Context, h2i *Html2Image) ([]byte, error) {
	var buf []byte
	document := fmt.Sprintf("<!doctype html><html><head>%s<style type=\"text/css\">%s</style></head><body>%s<script type=\"text/javascript\">%s</script></body></html>", h2i.Head, h2i.Css, h2i.Body, h2i.Js)
	document, err := htmlMinify(document)

	if err != nil {
		return nil, err
	}

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.DisableGPU,
		chromedp.Flag("headless", true),
		chromedp.NoSandbox,
	)

	timeoutContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	ctx, cancel = chromedp.NewExecAllocator(timeoutContext, opts...)
	defer cancel()

	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	if err = chromedp.Run(ctx, screenshot(document, h2i.Width, h2i.Height, &buf)); err != nil {
		return buf, err
	}

	return buf, nil
}

func htmlMinify(document string) (string, error) {
	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("image/svg+xml", svg.Minify)
	document, err := m.String("text/html", document)
	if err != nil {
		return "", err
	}

	return document, nil
}

func screenshot(document string, width, height int64, res *[]byte) chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.Navigate("about:blank"),
		chromedp.EmulateViewport(width, height),
		chromedp.ActionFunc(func(ctx context.Context) error {
			lctx, cancel := context.WithCancel(ctx)
			defer cancel()

			var wg sync.WaitGroup
			wg.Add(1)

			chromedp.ListenTarget(lctx, func(ev interface{}) {
				if _, ok := ev.(*page.EventLoadEventFired); ok {
					cancel()
					wg.Done()
				}
			})

			frameTree, err := page.GetFrameTree().Do(ctx)
			if err != nil {
				return err
			}

			if err = page.SetDocumentContent(frameTree.Frame.ID, document).Do(ctx); err != nil {
				return err
			}

			wg.Wait()

			return nil
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			err := emulation.SetDefaultBackgroundColorOverride().WithColor(&cdp.RGBA{0, 0, 0, 0}).Do(ctx)
			if err != nil {
				return err
			}

			*res, err = page.CaptureScreenshot().Do(ctx)
			if err != nil {
				return err
			}

			return nil
		}),
	}
}
