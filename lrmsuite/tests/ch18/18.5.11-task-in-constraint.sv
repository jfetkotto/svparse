// lrm: 18.5.11
// expect: error
// kind: semantic
module m;
  class C;
    rand int a;
    task t; endtask
    constraint c { t(); }
  endclass
endmodule
