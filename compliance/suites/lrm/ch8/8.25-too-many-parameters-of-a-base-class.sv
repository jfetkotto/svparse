// lrm: 8.25
// expect: error
// kind: semantic
// error-line: 12
//
// The list is that of the class to extend.
class C #(int p = 1);
  localparam int q = p;
  typedef logic [p:0] t;
  static function int f(); return p; endfunction
endclass
class E extends C#(1, 2);
  int z;
endclass
module m;
  E e;
  initial e = new;
endmodule
