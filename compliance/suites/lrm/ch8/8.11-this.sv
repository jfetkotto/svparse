// lrm: 8.11
// expect: pass
module m;
  class C;
    int x;
    function new(int x); this.x = x; endfunction
    function C self(); return this; endfunction
  endclass
endmodule
