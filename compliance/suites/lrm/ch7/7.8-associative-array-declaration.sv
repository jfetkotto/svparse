// lrm: 7.8
// expect: pass
// An associative array is declared with its index type in the brackets, and
// gets an element when one is written.
module m;
  function automatic int f();
    int by_int [int];
    by_int[100] = 1;
    by_int[-5] = 2;
    return by_int.num();
  endfunction
  if (f() != 2) $error("num is %0d", f());
endmodule
