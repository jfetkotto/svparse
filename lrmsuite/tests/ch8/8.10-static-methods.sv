// lrm: 8.10
// expect: pass
module m;
  class C;
    static int n;
    static function int next(); n++; return n; endfunction
  endclass
  int x;
  initial x = C::next();
endmodule
