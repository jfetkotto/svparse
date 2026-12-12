// lrm: 7.9.4 7.9
// expect: pass
// first(k) sets k to the smallest index and returns 1.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    r = a.first(k);
    return r * 10 + (k == "a");
  endfunction
  if (f() != 11) $error("first gives %0d", f());
endmodule
