// lrm: 7.10.2.7 7.10.2
// expect: pass
// push_back(v) adds v after the last element.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    q.push_back(7);
    return q[3] * 10 + q.size();
  endfunction
  if (f() != 74) $error("push-back gives %0d", f());
endmodule
