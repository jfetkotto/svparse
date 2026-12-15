// lrm: 7.10.2.2 7.10.2
// expect: pass
// insert(i, v) puts v before element i.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    q.insert(1, 9);
    return q[0] * 1000 + q[1] * 100 + q[2] * 10 + q[3];
  endfunction
  if (f() != 1923) $error("insert gives %0d", f());
endmodule
