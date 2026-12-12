// lrm: 5.9
// expect: pass
// A string literal is in double quotes and is an unsigned array of 8-bit
// characters.
module m;
  localparam string s = "hello";
  logic [8*5:1] v = "hello";
  if ($bits("abc") != 24) $error("bits");
  if ("abc" != 24'h616263) $error("value");
  if (s != "hello") $error("string parameter");
  if ("" !== 8'h00) $error("empty");
endmodule
