// lrm: 18.3
// expect: pass
class pkt;
  rand bit [7:0] addr;
  randc bit [1:0] kind;
  constraint c { addr inside {[1:100]}; }
endclass
module m;
  pkt p = new;
  initial begin
    if (!p.randomize()) $error("fail");
  end
endmodule
