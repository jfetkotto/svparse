// lrm: 11.10.2 11.10
// expect: pass
// A string literal assigned to a wider variable is padded with zeros on the
// left; to a narrower one it loses its leftmost characters.
module m;
  localparam logic [8*5-1:0] B = "abc";
  localparam logic [8*2-1:0] C = "abc";
  if (B !== 40'h0000616263) $error("padded is %h", B);
  if (C !== 16'h6263) $error("truncated is %h", C);
endmodule
