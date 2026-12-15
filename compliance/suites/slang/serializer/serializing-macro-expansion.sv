
`define print_msg(LEVEL, MSG, CTX) \
    begin \
        if (CTX.should_print(LEVEL)) begin \
            CTX.print_msg(MSG); \
        end \
    end

class C;
    int level = 0;
    function logic should_print(int log_level);
        return level >= log_level;
    endfunction
    function void print_msg(string msg);
        $display("%s\n", msg);
    endfunction
endclass

module top;
    C c;
    initial
        `print_msg(0, "msg", c)
endmodule
