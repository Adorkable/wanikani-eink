# Roadmap

Ideas, roughly in order. Nothing here is promised.

## Next

- **Make "the question changed" obvious.** Going from meaning to reading on
  the same item only flips the band (outlined → black), with an empty answer
  box. On e-ink that can look like nothing happened. "Confirm correct
  answers" in Settings helps in the meantime.
- **Lessons.**
  - Show the lesson count on the home screen.
  - Lessons come in batches (default 5) in WaniKani order.
  - Teaching screens reuse the answer-sheet tabs, full-screen.
  - A practice quiz uses the review engine without submitting.
  - Each passed item is started with `PUT /assignments/:id/start` through
    the submit queue. The token then also needs `assignments:start`.
- **Exclude this item.** Local only: the WaniKani API has no exclude, so the
  item stays due on WaniKani.

## Later

- **More devices** The Kindle frontend currently targets the Paperwhite 2
  only. Other i.MX models mostly need their own e-ink refresh structs and
  screen sizes.
- **Item order options.** Currently shuffled, with meaning then reading per
  item.
- **Kanji font choice** for practice.
- **Japanese keyboards**
- **Handwriting input** for kana and kanji.
