// lrm: 23.9
// expect: error
// kind: semantic
// error-line: 14
//
// The list belongs to the prefix of a name.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
module m;
  int i;
  initial i = C#(undefd + 1)::q;
endmodule
