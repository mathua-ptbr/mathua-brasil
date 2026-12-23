# Séries de Taylor do seno e do cosseno

As séries de Taylor do seno e do cosseno em torno de zero são séries de potências cujos coeficientes vêm do ciclo de quatro etapas das derivadas.

## A série do seno

Apenas as potências ímpares sobrevivem, porque toda derivada de ordem par do seno se anula em zero. A série é
\(\sin x = x - x^{3}/6 + x^{5}/120 - x^{7}/5040 + \cdots\). Em \(x = 1\) os quatro primeiros termos dão
\(1 - 0,16667 + 0,00833 - 0,00020 = 0,84147\), que coincide com \(\sin 1\) até a quinta casa decimal.
Quatro termos já alcançam essa precisão, porque o fatorial em cada denominador cresce rapidamente.

## A série do cosseno

O cosseno conserva as potências pares e começa em 1. A série é
\(\cos x = 1 - x^{2}/2 + x^{4}/24 - x^{6}/720 + \cdots\). Em \(x = 1\) os quatro primeiros termos dão
\(1 - 0,5 + 0,04167 - 0,00139 = 0,54028\), enquanto \(\cos 1 = 0,54030\). Os dois coincidem até a terceira
casa decimal; a diferença é do tamanho do próximo termo.

## Lendo um coeficiente

Um coeficiente é lido diretamente do padrão dos fatoriais. Na série do seno, o termo em
\(x^{5}\) tem coeficiente \(1/120\), enquanto o termo em \(x^{6}\) está ausente, logo seu coeficiente é
zero. Na série do cosseno, o termo em \(x^{6}\) tem coeficiente \(-1/720 \approx -0,00139\). Em
ambas as séries, o coeficiente de \(x^{n}\) é o valor da \(n\)-ésima derivada em zero dividido
por \(n!\). Nenhuma das séries precisa de qualquer restrição sobre \(x\).

O fatorial no denominador é o que faz as duas séries convergirem em toda parte.
