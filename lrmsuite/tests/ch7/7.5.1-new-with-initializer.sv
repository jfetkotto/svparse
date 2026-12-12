// lrm: 7.5.1 7.5
// expect: pass
// new[n] sizes the array with default elements; new[n](src) copies src as
// far as it reaches.
module m;
  function automatic int f();
    int d [], e [];
    d = new[2];
    d[1] = 7;
    e = new[4](d);
    return e.size() * 100 + e[1] * 10 + e[3];
  endfunction
  if (f() != 470) $error("new[] gives %0d", f());
endmodule
