
module Sub #(parameter int ID = 0);
    int id;
    export "DPI-C" function read_id;
    function int read_id(); return id; endfunction
    initial id = ID;
endmodule

module Top;
    Sub #(.ID(10)) m0();
    Sub #(.ID(20)) m1();
endmodule
