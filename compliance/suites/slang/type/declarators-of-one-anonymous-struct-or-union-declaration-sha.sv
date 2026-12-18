
module m #(parameter int W = 1)(input struct packed { logic [W-1:0] a; } p1, p2);
    struct { int a; } s1[2], s2;
    union packed { int a; } u1, u2;
    struct { struct { int x; } f1, f2; } n;
    wire struct packed { logic b; } w1, w2;
    struct { int a; } s3;
endmodule

module top;
    m #(1) m1(.p1('0), .p2('0));
    m #(4) m2(.p1('0), .p2('0));
endmodule
