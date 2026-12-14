# WaniKani for E-Ink

[![Test](https://github.com/Adorkable/rmwani-kani/actions/workflows/test.yml/badge.svg)](https://github.com/Adorkable/rmwani-kani/actions/workflows/test.yml)

- [x] Reviews 
- [ ] Lessons
- [ ] 日本語 keyboard?

The app requires a **WaniKani API token** with these permissions:
   - `reviews:create` to send your answers
   - `study_materials:create` and `study_materials:update` to save notes and
     synonyms you edit on the tablet. Without them, reviews still work but
     edits are refused.

To create your API token go to wanikani.com → Settings → API Tokens or go [here](https://www.wanikani.com/settings/personal_access_tokens)

## Using it

- **Start reviews** loads everything that's due. Each item asks its meaning,
  then its reading. The band under the item says what's asked: **outlined
  white** for a meaning, **light gray** for a kanji reading, **black** for a
  vocabulary reading.
- **A right answer** moves straight on. The last answer stays in small type
  under the answer box. With **Confirm correct answers** on, you get a ✓ and
  press **Next** instead.
- **A wrong answer** opens the answer sheet. Its tabs are Reading, Meaning,
  Kanji/Radicals, Sentences and Stats, and it opens on the tab for the
  question you missed.
  - **Next →** moves on, and the item comes back later.
  - **Undo — typo** takes the answer back.
  - **Edit** changes your meaning/reading notes and synonyms on WaniKani.
  - If you add a synonym that matches what you typed, the answer counts as
    correct.
- **Top bar:**
  - **End** leaves at once and drops half-finished items, as on the website.
  - **Wrap up** finishes only the items you've started.
  - **Skip** (if enabled) puts the current item back in the queue.
- **Settings** (on Home):
  - **Lightning mode** moves on the moment the answer is right, without
    Enter. For meanings it waits until you've typed at least as many letters
    as the answer.
  - **Confirm correct answers**
  - **Show answer when wrong**: when off, you get a **Show answer** button.
  - **Exact match only**: no typo tolerance for meanings.
  - **Allow Undo**, **Allow Skip**
  - Which answer sheet tabs to show.
- **Syncing:** each finished item and each edit is sent to WaniKani
  immediately. With no wifi, they're saved on the tablet and sent later
  ("N to send" in the top bar).

# Supported Devices

## **reMarkable 2**
Runs inside the reMarkable interface through [xovi + AppLoad](https://github.com/asivery/rm-appload).

### Installation

1. **Get the app:** download `wanikani-remarkable-<version>.zip` from
   [Releases](https://github.com/Adorkable/rmwani-kani/releases) and unzip
   it or build it yourself.
2. **Copy it to the tablet:** 
   ```sh
   ./install-remarkable.sh    # or ./install-remarkable.sh root@<tablet wifi IP>
   ```
3. Open **AppLoad** on the tablet and start **WaniKani**.

To update the app later, get the new version (download or `./build-remarkable.sh`) and run `./install-remarkable.sh` again, then tap
**reload** in AppLoad.

### Changing the API token

The token is only entered on the tablet; nothing token-related goes over SSH.

**Paste instead of typing:** while the token screen is open, it shows an
address such as `http://10.11.99.1:8735` (USB cable) or your tablet's wifi
address, plus a 4-digit code. Open it in a browser on your computer, paste the
token, enter the code and press Save. The tablet checks the token with
WaniKani and the page tells you the result. The page only exists while the
token screen is open (at most 10 minutes), closes after a save or after 5 wrong
codes, and gets a new code each time.

## **Kindle Paperwhite 2**
Native app launched from [KUAL](https://www.mobileread.com/forums/showthread.php?t=203326).

### Installation 

1. **Get the app:** download `wanikani-kindle-<version>.zip` from
   [Releases](https://github.com/Adorkable/rmwani-kani/releases) and unzip
   it or build it yourself.
2. **Copy it to the tablet:**
   Copy the `wanikani/` folder into the Kindle's `extensions/` folder over USB, then eject.
3. Open KUAL and tap **WaniKani**.

To update the app later, copy the new `wanikani/` folder over the old one.

# Acknowledgement
Made using AI.

# License

[MIT](LICENSE).

The app bundles and builds on third-party work under its own licenses:

- **Noto Sans JP** (`app/fonts/`): SIL Open Font License 1.1. See
  `app/fonts/OFL.txt`. The build ships it alongside the app as
  `FONT-LICENSE.txt`.
- **Go runtime and libraries** (`golang.org/x/image`, `x/text`,
  `x/crypto/x509roots/fallback`): BSD 3-Clause. They are compiled into the
  backend binaries.

Every package ships `LICENSE.txt` (this app), `FONT-LICENSE.txt` and
`THIRD-PARTY-LICENSES.txt`. `tools/third-party-licenses.sh` generates the last
one from the modules actually compiled into each binary.

This is an unofficial, community-made app. It is not affiliated with or
endorsed by WaniKani or Tofugu, reMarkable, or Amazon.

WaniKani, reMarkable, and Kindle are trademarks of their respective owners.


