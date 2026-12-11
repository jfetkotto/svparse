// lrm: 6.23
// expect: pass
// type() takes an expression or a data type, and compares with == and !=.
module m;
  logic [7:0] a;
  bit [3:0] b;
  var type(a) c;
  var type(b) d;
  parameter type T = type(a);
  T e;
  if ($bits(c) != 8 || $bits(d) != 4 || $bits(e) != 8) $error("widths");
  if (type(a) != type(c)) $error("c is a's type");
  if (type(a) == type(b)) $error("different types");
  if (type(a + 8'd1) != type(logic [7:0])) $error("an expression's type");
  if (type(a) != type(logic [7:0])) $error("a type argument");
  if (type(a) === type(b)) $error("case equality of types");
endmodule
