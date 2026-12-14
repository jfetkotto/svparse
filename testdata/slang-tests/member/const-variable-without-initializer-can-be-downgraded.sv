
module top;
    function automatic int get_value();
        const static int value;
        return value;
    endfunction

    localparam int p = get_value();
endmodule
