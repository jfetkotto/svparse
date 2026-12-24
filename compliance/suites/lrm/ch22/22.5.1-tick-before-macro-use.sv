// lrm: 22.5.1 5.7.1 6.24.1
// expect: pass
// A tick in macro text is one token with the text a formal, or a macro use passed
// for it, gives; and a cast's tick stays one after a paste.
`define ONE 1
`define HEX h1F
`define FILL(v) '``v
`define CAST(w, x) w``'(x)
`define ID(x) x
module top;
  localparam logic [3:0] f = `FILL(`ONE);
  if (f != 4'b1111) $error("a fill literal");
  if (`FILL(`HEX) != 31) $error("a based literal");
  if (`CAST(4, 17) != 1) $error("a cast to a number");
  if (`CAST(`ID(4), 17) != 1) $error("a cast to a macro use");
endmodule
