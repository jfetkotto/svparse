
module m;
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
        chandle baz;
        int bar[];
    } Instr;

    typedef union tagged {
        void Invalid;
        int Valid;
    } VInt;

    typedef union tagged packed {
        struct packed {
            bit [4:0] reg1, reg2, regd;
        } Add;
        union tagged packed {
            bit [9:0] JmpU;
            struct packed {
                bit [1:0] cc;
                bit [9:0] addr;
            } JmpC;
        } Jmp;
    } InstrPacked;

    typedef union tagged packed {
        void Invalid;
        int Valid;
    } VIntPacked;
endmodule
