// lrm: 34.1 34.2 34.3 34.4 34.5
// expect: pass
module m;
  `pragma protect begin
  int x;
  `pragma protect end
endmodule
`pragma protect author="a", author_info="b"
`pragma protect encrypt_agent="x", encrypt_agent_info="1.0"
`pragma protect encoding=(enctype="base64", line_length=76, bytes=12)
`pragma protect data_keyowner="o", data_method="aes128-cbc", data_keyname="k"
`pragma protect key_keyowner="o", key_method="rsa", key_keyname="k"
`pragma protect digest_keyowner="o", digest_key_method="rsa", digest_method="sha1"
`pragma protect comment="c"
`pragma protect viewport=(object="m", access="r")
`pragma protect runtime_license=(library="l", entry="e", feature="f", exit="x", match=1)
`pragma protect decrypt_license=(library="l", entry="e", feature="f", exit="x", match=1)
`pragma protect reset
