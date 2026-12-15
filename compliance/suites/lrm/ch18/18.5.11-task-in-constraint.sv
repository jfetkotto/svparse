// lrm: 18.5.11
// expect: error
// kind: semantic
// error-line: 9
module m;
  class C;
    rand int a;
    task t; endtask
    constraint c { t(); }
  endclass
endmodule
