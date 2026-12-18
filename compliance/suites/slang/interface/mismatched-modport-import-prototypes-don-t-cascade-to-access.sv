
interface I;
    modport u(import task D(input int a, input int b));
    modport v(import task D(input int x, input int y, input int z));
    task D(input int x, input int y); endtask
endinterface
module user1(I.u b); initial b.D(1, 2); endmodule
module user2(I.v b); initial b.D(1, 2, 3); endmodule
module top;
    I i();
    user1 u1(i.u);
    user2 u2(i.v);
endmodule
