// lrm: 7.10.2.5 7.10.2
// expect: pass
// pop_back() removes and returns the last element.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    int v = q.pop_back();
    return v * 10 + q.size();
  endfunction
  if (f() != 32) $error("pop-back gives %0d", f());
endmodule
