package dev.oneo.nsgo;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;

/** Reads the Go runtime's wire format and samples its cycles through Keyframes. */
public final class KeyframesCheck {
    public static void main(String[] args) throws IOException {
        DataInputStream in = new DataInputStream(new BufferedInputStream(System.in));
        try (DataOutputStream out = new DataOutputStream(new BufferedOutputStream(System.out))) {
            int cases = in.readInt();
            for (int i = 0; i < cases; i++) {
                Keyframes frames = Keyframes.read(in);
                out.writeLong(frames.duration);
                out.writeLong(frames.delay);
                out.writeInt(frames.iterations);
                out.writeInt(frames.fill);
                out.writeInt(frames.steps.length);
                for (float[] step : frames.steps) {
                    for (float field : step) out.writeFloat(field);
                }
                int width = in.readInt();
                int height = in.readInt();
                Look base = new Look();
                base.opacity = in.readFloat();
                base.scaleX = in.readFloat();
                base.scaleY = in.readFloat();
                base.rotation = in.readFloat();
                base.translateX = in.readFloat();
                base.translateY = in.readFloat();
                int samples = in.readInt();
                for (int j = 0; j < samples; j++) {
                    write(out, frames.apply(base, frames.shown(true, true, in.readFloat()), width, height));
                }
                // The look during the delay, before the animator runs, and after it ended.
                write(out, sample(frames, base, true, width, height));
                write(out, sample(frames, base, false, width, height));
            }
            if (in.read() != -1) throw new IOException("unread keyframe fixture data");
        }
    }

    /** The look an animator that started, and has not ended, or has, shows as NsgoView.paint applies it. */
    private static Look sample(Keyframes frames, Look base, boolean started, int width, int height) {
        float x = frames.shown(started, false, 0.5f);
        return x >= 0 ? frames.apply(base, x, width, height) : base;
    }

    private static void write(DataOutputStream out, Look look) throws IOException {
        out.writeFloat(look.opacity);
        out.writeFloat(look.scaleX);
        out.writeFloat(look.scaleY);
        out.writeFloat(look.rotation);
        out.writeFloat(look.translateX);
        out.writeFloat(look.translateY);
    }

    public static float interpolate(float x1, float y1, float x2, float y2, float x) {
        return (float) Animator.bezier(x1, y1, x2, y2, x);
    }
}
