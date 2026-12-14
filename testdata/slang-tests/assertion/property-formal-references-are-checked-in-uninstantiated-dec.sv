
module top;
    logic clk, a, b;
    default clocking @(posedge clk); endclocking

    property p1(property x); x |-> a; endproperty
    property p2(property x); x |=> a; endproperty
    property p3(property x); x ##1 a; endproperty

    property p4(property x); a |-> x; endproperty
    property p5(sequence s, property x); s #=# (x and not x); endproperty
    sequence s1(sequence s); first_match(s) ##1 s.triggered; endsequence
endmodule
