
interface Iface;
endinterface

module m;
    localparam int foo = 3;
    if (1) begin : asdf
        Iface i[foo]();
    end
    n #(foo) n1(asdf.i[0]);
endmodule

module n #(parameter count)(Iface i);
endmodule
