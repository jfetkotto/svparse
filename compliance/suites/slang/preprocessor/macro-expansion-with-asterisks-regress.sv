
`define FOO(x) x
`define BAR(x=(*)) x
`FOO(*)
`FOO( *)
`FOO( * )
`BAR()
