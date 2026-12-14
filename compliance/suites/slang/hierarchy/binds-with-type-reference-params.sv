
module Probe #(parameter type T = bit)(input T a);
endmodule

module Dut #(parameter type T = bit[3:0])(input T a);
endmodule

module top(input bit[3:0] a);
    Dut #(.T(bit[3:0])) dut(.a(a));
    Dut #(.T(bit[7:0])) wide_dut(.a(8'b0));
endmodule

bind Dut Probe #(.T(type(a))) dut_probe(.a(a));
bind top.dut Probe #(type(a)) instance_probe(.a(a));
