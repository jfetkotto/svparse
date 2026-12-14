// lrm: 7.9.7 7.9
// expect: pass
// prev(k) moves k to the next smaller index, returning 0 before the first.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    k = "c";
    r = a.prev(k);
    if (k != "b") return -1;
    k = "a";
    return r * 10 + a.prev(k);
  endfunction
  if (f() != 10) $error("prev gives %0d", f());
endmodule
