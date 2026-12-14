
module top;
    typedef enum { Red, Green, Blue } Colors;
    Colors C;
    int i;
    initial begin
        C++;
        ++C;
        C--;
        --C;
        C = Colors'(C + 1);
        C = C.next();
        i = C;
        i++;
    end
endmodule
