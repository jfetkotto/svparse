// lrm: 9.6.2 9.6
// expect: pass
// disable stops a named block or task, by simple or hierarchical name.
module m;
  task t; #10; endtask
  initial begin : blk
    fork t; join_none
    disable t;
    disable m.t;
    disable blk;
  end
endmodule
