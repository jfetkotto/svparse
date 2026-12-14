
module m;
    specify
        specparam PATHPULSE$ = (1:2:3, 4:5:6);
        specparam PATHPULSE$a$b = (1:2:3, 4:5:6);
    endspecify
endmodule

module m1;
    specify
        specparam PATHPULSE$ = 1;
        specparam PATHPULSE$a$b = 1;
    endspecify
endmodule

module m2;
    specify
        specparam PATHPULSE$ = (1);
        specparam PATHPULSE$a$b = (1);
    endspecify
endmodule
