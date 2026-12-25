// lrm: 8.5
// expect: error
// kind: semantic
// error-line: 11
//
// v belongs to each object, so C#(2)::v is the property of none.
class C #(int p = 1);
  int v;
endclass
module m;
  localparam int a = C#(2)::v;
  int i;
  initial i = a;
endmodule
