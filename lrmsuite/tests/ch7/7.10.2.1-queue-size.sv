// lrm: 7.10.2.1 7.10.2
// expect: pass
// size() is the number of elements.
module m;
  function automatic int f();
    int q [$] = '{1, 2, 3};
    return q.size();
  endfunction
  if (f() != 3) $error("size gives %0d", f());
endmodule
