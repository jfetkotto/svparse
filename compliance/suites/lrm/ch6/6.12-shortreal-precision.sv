// lrm: 6.12 6.12.1 6.24.1
// expect: pass
module m;
  localparam shortreal P = 16777217.0;
  function automatic real arg(input shortreal x);
    return x;
  endfunction
  function automatic shortreal ret();
    return 16777217.0;
  endfunction
  if (P != 16777216.0) $error("shortreal parameter");
  if (shortreal'(16777217) != 16777216.0) $error("shortreal cast");
  if (arg(16777217.0) != 16777216.0) $error("shortreal argument");
  if (ret() != 16777216.0) $error("shortreal return");
  if (real'(16777217.0) != 16777217.0) $error("real precision");
  localparam Wide = shortreal'(0 ? {150000{8'h41}} : 64'h1000001000000001);
  if ($shortrealtobits(Wide) !== 32'h5d800001) $error("wide integral conversion");
endmodule
