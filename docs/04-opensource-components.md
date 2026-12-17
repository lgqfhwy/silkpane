# Third-party components

Silkpane's own code uses the [MIT License](../LICENSE). Each dependency retains its upstream license. [go.mod](../go.mod) lists versions and [go.sum](../go.sum) records module checksums.

| Purpose | Components |
| --- | --- |
| Desktop window, rendering, editors and media | [MyGo](https://github.com/egoist/mygo), [purego](https://github.com/ebitengine/purego), [go-text/typesetting](https://github.com/go-text/typesetting) |
| Markdown and HTML | [Goldmark](https://github.com/yuin/goldmark), [x/net](https://github.com/golang/net) |
| JSON | [GJSON](https://github.com/tidwall/gjson), [Pretty](https://github.com/tidwall/pretty), [Match](https://github.com/tidwall/match) |
| Encodings and images | [x/text](https://github.com/golang/text), [x/image](https://github.com/golang/image) |
| PDF output and supporting libraries | [GoPDF](https://github.com/signintech/gopdf), [GoFPDI](https://github.com/phpdave11/gofpdi), [pkg/errors](https://github.com/pkg/errors) |

The release packages include the project license and THIRD_PARTY_NOTICES.txt. The packaging script reads licenses from the Go toolchain and downloaded modules, including the Apache-licensed Ebitengine shader compiler adapted by MyGo. Review nested notices and any new dependencies before updating the release toolchain.

The desktop builds use system libraries for PDF viewing and video decoding. The release packages do not redistribute the demonstration media or those system libraries. See [Daylight credits](../test_file/Credits.md) before reusing any photograph, clip, still or illustrated sample.
