# Integrais de potências de seno e cosseno

Uma integral de uma potência de seno ou cosseno é calculada reduzindo o expoente até que a integral restante seja elementar.

## A fórmula de redução

A integração por partes fornece

\[
\int \sin^{n}x\,dx = -\frac{1}{n}\sin^{n-1}x\cos x + \frac{n-1}{n}\int \sin^{n-2}x\,dx.
\]

Aplicada a \(n = 3\), o resultado é \(-\frac{1}{3}\sin^{2}x\cos x - \frac{2}{3}\cos x\). No
intervalo de 0 a \(\pi/2\) isso resulta em \(2/3\), pois os termos em cosseno se anulam no limite
superior e contribuem com \(1 - 1/3\) no limite inferior. Cada aplicação reduz o expoente em
duas unidades, de modo que a redução troca uma potência do seno por um cosseno fora da integral.

## Potências ímpares e pares

Uma potência ímpar se resolve pela substituição \(u = \cos x\). Uma potência par precisa da
identidade do arco duplo. Para \(\sin^{2}x = (1 - \cos 2x)/2\) a integral de 0 a \(\pi/2\) é
\(\pi/4 \approx 0,7854\); a integral de \(\sin^{4}x\) no mesmo intervalo é
\(3\pi/16 \approx 0,5890\).

## Produtos de Wallis

Escrevendo \(W_{n}\) para a integral de \(\sin^{n}x\) de 0 a \(\pi/2\), a redução fornece
\(W_{n} = \frac{n-1}{n}W_{n-2}\), com \(W_{0} = \pi/2\) e \(W_{1} = 1\). Então
\(W_{2} = \pi/4 \approx 0,7854\), \(W_{3} = 2/3\) e \(W_{4} = 3\pi/16\). As razões
\(W_{n}/W_{n-1}\) se multiplicam para formar o produto de Wallis para \(\pi\), que converge
lentamente porque cada fator é próximo de 1.

A paridade do expoente decide qual redução usar.
