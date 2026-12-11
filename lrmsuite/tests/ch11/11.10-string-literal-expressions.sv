// lrm: 11.10 11.10.1 11.10.2 11.10.3
// expect: pass
module m;
  localparam logic [8*3-1:0] A = "abc";
  localparam logic [8*5-1:0] B = "abc";
  localparam logic [8*2-1:0] C = "abc";
  if (A !== 24'h616263) $error("exact");
  if (B !== 40'h0000616263) $error("padded with zeros on the left");
  if (C !== 16'h6263) $error("truncated on the left");
  if ("ab" + 1 != 24930 + 1) $error("string literal as a number");
  if (("a" == "a") !== 1 || ("a" == "b") !== 0) $error("compare");
  if ({"a", "b"} !== 16'h6162) $error("concatenation");
  if ("" !== 8'h00) $error("empty string literal is one NUL byte");
endmodule
