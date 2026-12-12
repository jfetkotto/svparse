// lrm: 24.6
// expect: pass
// An anonymous program holds only tasks, functions, classes and covergroups.
program;
  function void f(); endfunction
  class C; endclass
endprogram
module m; endmodule
