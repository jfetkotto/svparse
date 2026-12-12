// lrm: 13.4.1
// expect: pass
// A function that never assigns its name returns the default value; it is
// not a compile error.
module m;
  function int f(); endfunction
endmodule
