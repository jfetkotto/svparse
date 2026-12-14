
package P;
    typedef bit [3:0] hidden_t;
    class C #(parameter type U = hidden_t);
    endclass
endpackage

module Probe #(parameter type T = bit);
endmodule

module Dut;
endmodule

module top;
    Dut dut();
    bind dut Probe #(.T(P::C#())) dut_probe();
endmodule
