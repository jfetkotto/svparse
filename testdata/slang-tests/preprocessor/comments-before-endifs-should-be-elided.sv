
module my_mod #(
        parameter int PARAM_A = 1 //! One comment
        `ifdef MYDEF
        ,
        parameter int PARAM_B = 1 //! Another comment
        `endif
)();
endmodule
