// lrm: 7.9.1 7.9
// expect: pass
// num() and size() both give the number of entries.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    return a.num() * 10 + a.size();
  endfunction
  if (f() != 33) $error("num-and-size gives %0d", f());
endmodule
