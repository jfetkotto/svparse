// lrm: 35.9
// expect: pass
module m;
  import "DPI-C" context task t();
  initial begin
    fork t(); join_none
    disable fork;
  end
endmodule
