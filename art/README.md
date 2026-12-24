# The pictures

Google's Gemini painted them, with the `gemart` tool of `tiny_dino_go`. It
needs `GEMINI_API_KEY`. The prompts are in `src/`. Pictures that exist are
skipped, so delete one, or use `-only NAME -force`, to make it again.

From the `tiny_dino_go` folder:

    A=../tinyweather/art/src
    go run ./tools/gemart -prompts $A/base.txt -out $A
    go run ./tools/gemart -prompts $A/scenes.txt -ref $A/clear_day.jpeg -out $A
    go run ./tools/gemart -prompts $A/icon_base.txt -ref $A/clear_day.jpeg -out $A
    go run ./tools/gemart -prompts $A/icons.txt -ref $A/icon_partly_day.jpeg -out $A

`base.txt` makes the valley on a clear day. All other scenes are repainted from
that picture, so they show the same place.

Then, from this project's folder, turn them into Go code (`*_gen.go`) and
preview pictures (`preview/`):

    go run ./tools/artconv

It darkens bright skies so that white text can be read, fades the bottom into
the page's colour, and cuts the icons out of their magenta background. The big
digits come from `go run ./tools/digits`.
