
module leaf #(parameter int P = 0);
endmodule

module sub;
endmodule

module top;
    leaf l();
    sub s();
endmodule

config cfg1;
    design top;
    cell work.leaf use #(.P(5));
    cell work.sub liblist work;
endconfig
