
primitive u_inv(output o, input i);
    table
        0 : 1;
        1 : 0;
    endtable
endprimitive

module top;
    interconnect w1, w2, w3, w4;
    wire x, y, z;
    buf g1(x, w1);
    buf g2(w2, y);
    tran s1(w3, z);
    u_inv p1(w4, x);
endmodule
