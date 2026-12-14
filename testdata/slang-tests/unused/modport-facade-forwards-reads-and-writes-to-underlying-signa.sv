
interface I;
    wire a;
    modport m(inout a);
endinterface

module user(I.m iface, output wire b);
    assign iface.a = 1'b1;
    assign b = iface.a;
endmodule

module top;
    I i();
    wire b;
    user u(i, b);
    initial $display(b);
endmodule
