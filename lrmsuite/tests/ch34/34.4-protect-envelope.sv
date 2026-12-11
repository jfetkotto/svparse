// lrm: 34.3 34.3.2
// expect: pass
// A protected envelope hides its encrypted text from the parser.
`pragma protect begin_protected
`pragma protect encrypt_agent="x"
`pragma protect data_method="aes128-cbc"
`pragma protect encoding=(enctype="base64")
`pragma protect data_block
QUJDREVGR0hJSktMTU5PUA==
`pragma protect end_protected
module m; endmodule
