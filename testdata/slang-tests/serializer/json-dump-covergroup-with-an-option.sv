
class C3;
    logic clk, y, c;

    covergroup g2 ();

        e: coverpoint y iff (clk) {
            option.weight = 2;
        }
        cross e, y {
            option.weight = c;
        }
    endgroup
endclass

