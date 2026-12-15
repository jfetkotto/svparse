
module m #(parameter p = 1);
    (* foo = p *)
    generate
        if (p) begin : a
        end
    endgenerate
endmodule
