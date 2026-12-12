// lrm: 13.5.2
// expect: pass
module m;
  task automatic t(const ref int a); $display(a); endtask
endmodule
