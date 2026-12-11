// lrm: 3.8
// expect: pass
module m;
  function int f(); return 1; endfunction
  task t; endtask
endmodule
package p;
  function int g(); return 1; endfunction
  task u; endtask
endpackage
program q;
  function int h(); return 1; endfunction
endprogram
