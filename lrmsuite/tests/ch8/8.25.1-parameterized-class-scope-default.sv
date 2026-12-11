// lrm: 8.25.1
// expect: pass
// "C#()::" names the default specialization.
module m;
  class C #(int N = 2); static function int f(); return N; endfunction endclass
  int x;
  initial x = C #()::f();
endmodule
