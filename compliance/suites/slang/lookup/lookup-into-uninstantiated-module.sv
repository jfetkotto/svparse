
module m #(parameter p);
    UnknownMod #(3) um(1,2);
endmodule

module top;
    m #(1) m1();
    initial m1.um.foo.bar = 1;
endmodule
