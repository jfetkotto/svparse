
module f1(input a, output y);
    specify
        specparam PATHPULSE$ = (3);
        specparam PATHPULSE$q$a = (3);
        specparam PATHPULSE$a$y = 4;
        (a => y) = PATHPULSE$;
    endspecify
endmodule
