
module child;
    parameter mode = "short";
    parameter r = 1;
    parameter s = 4'sd3;
    parameter [3:0] fixed = 1;
    parameter signed sgn = 1;
    parameter unsigned usgn = -1;

    if ($bits(mode) != 104) $error("mode is %0d bits", $bits(mode));
    if (mode != "a_longer_mode") $error("bad mode");
endmodule

module top;
    child by_defparam ();
    defparam by_defparam.mode = "a_longer_mode";
    defparam by_defparam.r = 2.5;
    defparam by_defparam.s = 64'd5;
    defparam by_defparam.fixed = 4'd9;
    defparam by_defparam.sgn = 16'sd5;
    defparam by_defparam.usgn = 6'd5;
    child #(.mode("a_longer_mode")) by_override ();
endmodule
