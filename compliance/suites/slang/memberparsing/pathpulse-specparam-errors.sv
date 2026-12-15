
module m;
    specparam PATHPULSE$ = (1:2:3, 4:5:6);
    specify
        specparam PATHPULSE$a$b = 1;
        specparam a = (1:2:3, 4:5:6);
    endspecify
endmodule
