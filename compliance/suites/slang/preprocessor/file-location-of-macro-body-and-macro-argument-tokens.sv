
`define BODY foo
`define ARG(x) x
`define OUTER(x) `ARG(x)
`define INNER quux
`define NEST `INNER
`BODY `ARG(bar) `OUTER(baz) qux `NEST
