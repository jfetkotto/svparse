// lrm: 8.19
// expect: pass
module m;
  class C;
    const int a = 1;
    const int b;
    static const int c = 3;
    const int arr [2] = '{1, 2};
    function new(); b = 2; endfunction
  endclass
endmodule
