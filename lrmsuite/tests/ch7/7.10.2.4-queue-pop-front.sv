// lrm: 7.10.2.4 7.10.2
// expect: pass
// pop_front() removes and returns the first element.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    int v = q.pop_front();
    return v * 10 + q.size();
  endfunction
  if (f() != 12) $error("pop-front gives %0d", f());
endmodule
