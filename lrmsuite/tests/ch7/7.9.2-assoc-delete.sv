// lrm: 7.9.2 7.9
// expect: pass
// delete(k) removes one entry; delete() removes them all.
module m;
  function automatic int f();
    int a [string];
    string k;
    int r;
    a["b"] = 2; a["a"] = 1; a["c"] = 3;
    a.delete("b");
    if (a.num() != 2) return -1;
    a.delete();
    return a.num();
  endfunction
  if (f() != 0) $error("delete gives %0d", f());
endmodule
