
module uninst;
    submod #(
        .PARAM2 ('{default: 0})
    ) i_submod ();
endmodule

module submod #(
    parameter int PARAM2[1:0] = '{default: 0}
    );
endmodule

module empty;
endmodule
