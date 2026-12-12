// lrm: 13.4.4
// expect: pass
module m;
  function void f(); fork #1; join_none endfunction
  initial f();
endmodule
