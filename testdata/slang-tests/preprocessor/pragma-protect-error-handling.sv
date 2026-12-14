
`pragma protect
`pragma protect (a=1)
`pragma protect "foo"
`pragma protect foo=(1, 2, 3)
`pragma protect author=1
`pragma protect runtime_license
`pragma protect runtime_license=(8'd4)
`pragma protect runtime_license=(8'd4, library=foo, foo=bar, match=(1,2))
`pragma protect viewport
`pragma protect viewport=(1, 2)
`pragma protect viewport=(foo=1, bar=2)
`pragma protect viewport=(object=1, access=2)
`pragma protect viewport=(object="hello", access="world")
`pragma protect begin=1
`pragma protect begin
`pragma protect end
`pragma protect end
`pragma protect end
`pragma protect end_protected
`pragma protect encoding=1
`pragma protect encoding=(1, foo=bar, enctype="blah", line_length=32'dx, bytes=9e99)
`pragma protect encoding=32'd
`pragma protect begin_protected, /
