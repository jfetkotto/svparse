// lrm: 7.9.6 7.9
// expect: pass
// next(k) moves k to the next larger index, returning 0 past the last.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    k = "a";
    r = a.next(k);
    if (k != "b") return -1;
    k = "c";
    return r * 10 + a.next(k);
  endfunction
  if (f() != 10) $error("next gives %0d", f());
endmodule
