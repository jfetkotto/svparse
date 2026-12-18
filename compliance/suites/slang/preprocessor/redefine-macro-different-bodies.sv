
`define FOO(x, y     = 1+1) asdf bar   baz
`define FOO(x, y     = 1   +1) asdf bar   baz
`define FOO(x, y     = 1   +1) asdf bar baz
`define FOO(x, y     = 1   +1) asdf bzr baz
`define FOO(x, y     = 1   +1) asdf baz
`define FOO(x, z, y     = 1   +1) asdf baz
`define FOO(x, z, y) asdf baz
`define FOO(x, z, y) asdf /**/ baz
`define FOO(x, z, b) asdf /**/ baz
`define FOO asdf /**/ baz
