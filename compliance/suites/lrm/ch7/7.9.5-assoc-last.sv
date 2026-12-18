// lrm: 7.9.5 7.9
// expect: pass
// last(k) sets k to the largest index and returns 1.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    r = a.last(k);
    return r * 10 + (k == "c");
  endfunction
  if (f() != 11) $error("last gives %0d", f());
endmodule
