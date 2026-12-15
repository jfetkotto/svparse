
module Probe #(parameter type T = bit);
endmodule

module Dut;
    typedef bit [3:0] local_t;
endmodule

module top;
    Dut dut();
    bind dut Probe #(.T(local_t)) dut_probe();
endmodule
