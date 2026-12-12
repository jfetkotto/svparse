// lrm: 7.10.2.3 7.10.2
// expect: pass
// delete(i) removes element i; delete() removes all.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    q.delete(0);
    if (q[0] != 2) return -1;
    q.delete();
    return q.size();
  endfunction
  if (f() != 0) $error("delete gives %0d", f());
endmodule
