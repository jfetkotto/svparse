// lrm: 6.23 11.2.1
// expect: pass
// The operand of type() is not evaluated, so a variable there leaves an
// expression constant: in a range, a replication count, a part select and the
// value of a class parameter.
class C #(int p = 1, type T = int);
  localparam int V = p;
  localparam int B = $bits(T);
endclass
module m;
  logic [7:0] w;
  int arr [4];
  int r;
  logic [type(w)'(3):0] x;
  logic [(type(w) == type(int)):0] y;
  assign x = {type(w)'(2){2'b01}};
  assign y = w[type(w)'(0):0];
  if ($bits(x) != 4 || $bits(y) != 1) $error("ranges");
  if (C#(type(w)'(3))::V != 3) $error("a cast");
  if (C#(1, type(arr[r]))::B != 32) $error("a type");
  C#(type(w) == type(logic [7:0]), type(w)) c;
endmodule
