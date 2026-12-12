// lrm: 7.10.2.6 7.10.2
// expect: pass
// push_front(v) adds v before the first element.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    q.push_front(7);
    return q[0] * 10 + q.size();
  endfunction
  if (f() != 74) $error("push-front gives %0d", f());
endmodule
