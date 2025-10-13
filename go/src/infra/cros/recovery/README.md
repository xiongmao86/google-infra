# PARIS - Recovery Library

[go/fleet-recovery-developer](http://go/fleet-recovery-developer)

TL;DR - after making changes in this directory run

```
make trees
make testf
make test
```

It is recommended to first run the fast tests using `make testf`. If those pass, then run the full test suite using `make test`.

And upload your change to gerrit with

```
git push origin HEAD:refs/for/main
```