# O núcleo do calor na reta real

O núcleo do calor é o perfil de temperatura produzido por uma unidade de calor liberada em um único ponto.

## A equação do calor

A equação do calor é \(u_{t}=u_{xx}\) para uma barra com difusividade unitária.

A taxa de variação da temperatura em um ponto é igual à curvatura do perfil nesse ponto. Um ponto quente tem curvatura negativa, então ele esfria enquanto seus vizinhos se aquecem.

O perfil \(\sin x\) decai como \(e^{-t}\sin x\), então em \(t=\ln 2\) sua amplitude foi reduzida à metade.

## O núcleo gaussiano

O núcleo é \(K(t,x)=\frac{1}{\sqrt{4\pi t}}e^{-x^{2}/(4t)}\) para tempo positivo.

Sua integral sobre a reta é 1 para todo tempo, então o calor total é conservado. Sua largura cresce como a raiz quadrada do tempo.

Em \(t=1\) e \(x=0\) o valor é \(1/\sqrt{4\pi}\), aproximadamente 0,2821. Em \(x=2\) aparece o fator \(e^{-1}\) e o valor é aproximadamente 0,1037.

## A fórmula de convolução

A solução com dado inicial \(f\) é \(u(t,x)=\int K(t,x-y)f(y)\,dy\).

O núcleo desliza sobre os dados e os média com um peso gaussiano. Para \(f(y)=y^{2}\) o resultado é \(x^{2}+2t\).

Em \(t=1\) e \(x=2\) isso dá 6. As derivadas \(u_{t}=2\) e \(u_{xx}=2\) coincidem.

O núcleo também é um limite, pois a gaussiana se estreita até um ponto quando o tempo tende a zero.
