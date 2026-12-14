
module m;
    typedef union tagged {
        void Invalid;
        int Valid;
    } VInt;

    VInt v;
    initial begin
        case (v) matches
            tagged Invalid : $display ("v is Invalid");
            tagged Valid .n : $display ("v is Valid with value %d", n);
        endcase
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

    int rf[];
    bit [9:0] pc;

    Instr instr;
    initial begin
        case (instr) matches
            tagged Add '{.r1, .r2, .rd} &&& (rd != 0) : rf[rd] = rf[r1] + rf[r2];
            tagged Jmp .j : case (j) matches
                                tagged JmpU .a : pc = pc + a;
                                tagged JmpC '{.c, .a}: if (rf[c] != 0) pc = a;
                            endcase
        endcase

        case (instr) matches
            tagged Add '{.*, .*, 0} : ; // no op
            tagged Add '{.r1, .r2, .rd} : rf[rd] = rf[r1] + rf[r2];
            tagged Jmp .j : case (j) matches
                                tagged JmpU .a : pc = pc + a;
                                tagged JmpC '{.c, .a} : if (rf[c] != 0) pc = a;
                            endcase
        endcase

        case (instr) matches
            tagged Add .s: case (s) matches
                                '{.*, .*, 0} : ; // no op
                                '{.r1, .r2, .rd} : rf[rd] = rf[r1] + rf[r2];
                          endcase
            tagged Jmp .j: case (j) matches
                                tagged JmpU .a : pc = pc + a;
                                tagged JmpC '{.c, .a} : if (rf[c] != 0) pc = a;
                                default: begin end
                           endcase
        endcase

        case (instr) matches
            tagged Add '{.r1, .r2, .rd} &&& (rd != 0) : rf[rd] = rf[r1] + rf[r2];
            tagged Jmp (tagged JmpU .a) : pc = pc + a;
            tagged Jmp (tagged JmpC '{.c, .a}) : if (rf[c] != 0) pc = a;
        endcase

        case (instr) matches
            tagged Add '{reg2:.r2,regd:.rd,reg1:.r1} &&& (rd != 0):
                                                        rf[rd] = rf[r1] + rf[r2];
            tagged Jmp (tagged JmpU .a) : pc = pc + a;
            tagged Jmp (tagged JmpC '{addr:.a,cc:.c}) : if (rf[c] != 0) pc = a;
        endcase
    end
endmodule
