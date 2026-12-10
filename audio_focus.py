"""Estimate repeating accompaniment and the foreground residual, in bounded windows."""
import sys
import numpy as np
import soundfile as sf
import librosa
from scipy.spatial.distance import cdist


def separate(y, foreground):
    spectrum = librosa.stft(y, n_fft=2048, hop_length=512)
    power = np.abs(spectrum)
    frames = power.shape[1]
    if frames < 8:
        return y
    # Find similar spectra outside a half-second neighborhood. Median power
    # across them estimates backing that recurs under different lead notes.
    distance = cdist(power.T, power.T, metric="cosine")
    distance = np.nan_to_num(distance, nan=2.)
    index = np.arange(frames)
    distance[np.abs(index[:, None] - index) <= min(22, frames//4)] = np.inf
    neighbors = np.argpartition(distance, min(5,frames//3)-1, axis=1)[:,:min(5,frames//3)]
    backing = np.minimum(power, np.median(power[:,neighbors],axis=2))
    residual = power - backing
    mask = residual**2 / (residual**2 + backing**2 + 1e-12)
    if not foreground:
        mask = 1-mask
    return librosa.istft(spectrum * mask, hop_length=512,length=len(y))


def focus_signal(y, mode, rate=22050):
    stride=rate*12
    overlap=rate
    out = np.empty_like(y)
    for start in range(0,len(y),stride):
        left=max(0,start-overlap)
        end=min(len(y),start+stride)
        block=y[left:min(len(y),end+overlap)]
        focused=separate(block,mode=="lead")
        out[start:end] = focused[start-left:end-left]
    return out


def main(source,dest,mode):
    y,rate=librosa.load(source,sr=22050,mono=True)
    with sf.SoundFile(dest,mode="w",samplerate=rate,channels=1) as out:
        out.write(focus_signal(y, mode, rate))

if __name__=="__main__":
    main(*sys.argv[1:])
