// lrm: 7.5
// expect: pass
// A dynamic array is declared with [] and starts empty; it can be assigned
// an array literal or a concatenation that grows it.
module m;
  function automatic int f();
    int d [];
    if (d.size() != 0) return -1;
    d = '{1, 2, 3};
    d = {d, 4};
    return d.size() * 10 + d[3];
  endfunction
  if (f() != 44) $error("dynamic array is %0d", f());
endmodule
