// lrm: 11.4.14.1 11.4.14
// expect: pass
// The operands of a streaming concatenation are concatenated first, then
// streamed as one bit stream.
module m;
  localparam logic [15:0] W = {<< 8 {8'hAB, 8'hCD}};
  localparam logic [15:0] X = {>> {8'hAB, 8'hCD}};
  if (W != 16'hCDAB) $error("<< 8 gives %h", W);
  if (X != 16'hABCD) $error(">> gives %h", X);
endmodule
