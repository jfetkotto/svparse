// lrm: 7.9.3 7.9
// expect: pass
// exists(k) is 1 when the entry is there and 0 when it is not.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    return a.exists("a") * 10 + a.exists("z");
  endfunction
  if (f() != 10) $error("exists gives %0d", f());
endmodule
