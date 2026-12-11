// lrm: 9.6 9.6.1 9.6.2 9.6.3
// expect: pass
module m;
  initial begin
    fork #1; #2; join_none
    wait fork;
    fork #1; join_none
    disable fork;
  end
  task t; endtask
  initial begin
    disable t;
    disable m.t;
  end
endmodule
