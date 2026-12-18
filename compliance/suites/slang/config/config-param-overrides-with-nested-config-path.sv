
config cfg1;
    design top;
    cell f use cfg2 : config;
endconfig

config cfg2;
    design f;
    cell f use #(.B(5));
endconfig

module f #(parameter int B);
endmodule

module top;
    f foo();
endmodule
