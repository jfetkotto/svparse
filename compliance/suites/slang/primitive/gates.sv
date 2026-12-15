
module m;
    wire foo;
    wire a, b, c;
    pullup (supply0, pull1) (foo);
    pmos #3 asdf [3:0][4][5] (foo, 1'b1, 1'b0), blah (foo, 1, 0), (foo, 1, 0);
    rtranif1 (foo, foo, 1), asdf2(foo, foo, 0);

    pmos #6 (a, b, c);

    and (a, 1, 0, 1, 0, 0, 0, 1, 0);
    buf (a, b, c, 1);

    logic [3:0] out, in, en;
    bufif0 ar[3:0] (out, in, en);

    wire [7:0] value1;
    wire [7:0] value2;
    cmos buffer[7:0](value2, value1, 1'b1, 1'b0);
endmodule
