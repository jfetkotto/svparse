// lrm: 6.8
// expect: pass
// "var x" with no type is a logic variable; "var [3:0] x" is logic [3:0].
module m;
  var x;
  var [3:0] y;
  if ($bits(x) != 1) $error("var x");
  if ($bits(y) != 4) $error("var [3:0] y");
  if (type(x) != type(logic)) $error("x is logic");
endmodule
