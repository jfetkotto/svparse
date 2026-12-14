
class T1;
    int b, c;
    bit en;
    covergroup cg;
        cp: coverpoint this.b iff (this.en) {
            bins lo = {[0:this.c]};
        }
        cq: coverpoint this.c;
        cx: cross cp, cq iff (this.en);
    endgroup
    function new();
        cg = new;
    endfunction
endclass

module top;
    int x;
    covergroup g;
        coverpoint this.x;
    endgroup
    T1 t = new;
endmodule
