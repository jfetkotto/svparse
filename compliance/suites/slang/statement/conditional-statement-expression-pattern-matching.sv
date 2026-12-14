
module m;
    localparam int foo = 2;
    int unsigned e, j;
    initial begin
        if (e matches foo &&& j > 0 &&& e matches .* &&& e matches .baz &&& baz > 2) begin
            j = baz;
        end
        else begin
            // Can't reference pattern var here.
            j = baz;
        end
    end

    typedef union tagged {
        struct {
            bit [4:0] reg1, reg2, regd;
        } Add;
        union tagged {
            bit [9:0] JmpU;
            struct {
                bit [1:0] cc;
                bit [9:0] addr;
            } JmpC;
        } Jmp;
    } Instr;

    Instr instr;
    initial begin
        if (instr matches (tagged Jmp (tagged JmpC '{cc:.c,addr:.a}))) begin
            j = 10'(c) + a;
        end

        if (instr matches (tagged Jmp .j) &&&
            j matches (tagged JmpC '{cc:.c,addr:.a})) begin
            e = 10'(c) + a;
        end
    end

    initial begin
        e = instr matches tagged Jmp tagged JmpC '{cc:.c,addr:.a} &&& foo > 1 ? 32'(a + 10'(c)) : 0;
    end
endmodule
