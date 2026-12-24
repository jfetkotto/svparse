// lrm: 22.5.1 5.6.1
// expect: pass
// "\x.NAME.y " with no `` is one identifier, up to the white space that ends it.
`define DECL(NAME) localparam int \x.NAME.y = 1;
`define USE \x.NAME.y
module top;
  `DECL(a)
  if (`USE != 1) $error("not one identifier");
endmodule
