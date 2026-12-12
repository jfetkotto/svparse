// lrm: 8.7
// expect: pass
module m;
  class C;
    int x;
    function new(int v);
      x = v;
    endfunction
  endclass
  C c;
  initial c = new(5);
endmodule
