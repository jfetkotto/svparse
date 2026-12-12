// lrm: 13.3.1 6.21
// expect: pass
// A static subroutine's variable initializer runs once, so this is the same
// variable on every call.
module m;
  function int counter();
    int n = 0;
    n++;
    return n;
  endfunction
endmodule
