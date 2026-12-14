
interface I;
endinterface

module m(interface a);
endmodule

module top;
    I a();
    m m1(.*);
endmodule
