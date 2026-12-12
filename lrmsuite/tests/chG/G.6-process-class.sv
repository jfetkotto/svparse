// lrm: G.6
// expect: pass
// std::process controls a running process.
module m;
  process p;
  initial begin
    p = process::self();
    if (p.status() != process::RUNNING) $error("status");
  end
endmodule
