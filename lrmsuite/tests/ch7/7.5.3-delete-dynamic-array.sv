// lrm: 7.5.3 7.5
// expect: pass
// delete() empties a dynamic array.
module m;
  function automatic int f();
    int d [] = '{1, 2, 3};
    d.delete();
    return d.size();
  endfunction
  if (f() != 0) $error("delete left %0d elements", f());
endmodule
