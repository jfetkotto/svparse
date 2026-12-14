
module Top();
    dut inst_0(inst1.intf_inst_1);
    dut inst_1(inst2.intf_inst_2);
    sub_1 inst1();
    sub_2 inst2();
endmodule

module dut(intf pi);
    parameter P = pi.P;
endmodule

module sub_1();
    intf #(3)intf_inst_1();
endmodule

module sub_2();
    intf #(4)intf_inst_2();
endmodule

interface intf();
    parameter P = 0;
endinterface
