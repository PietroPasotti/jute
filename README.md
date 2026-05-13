# jute 🐇

**juju-cute** — a tiny CLI mascot that greets you with a random juju tip every time you open a terminal.

## Usage

```
jute
```

## Sample output

```
╭────────────────────────────────────────────╮
│ Your ops file is beautiful, just like you! │
│ 🎀                                         │
╰────────────────────────────────────────────╯
 ╲

  (\(\
  ( -.-)  <loves juju>
  o_("")
   /|  |\
  (_)  (_)
  jute~
```

## Install

```bash
go install github.com/PietroPasotti/jute@latest
```

Or build from source:

```bash
git clone https://github.com/PietroPasotti/jute
cd jute
go build -o jute .
```

Add to your shell rc (`~/.bashrc`, `~/.zshrc`, etc.):

```bash
jute
```
