# Limites uniformes de funções contínuas

Um limite uniforme de funções contínuas é contínuo. Limites pontuais não precisam ser, então a uniformidade é exatamente a força de que este teorema necessita.

## A métrica uniforme

A distância entre funções limitadas é \(d(f,g) = \sup_x |f(x) - g(x)|\). A sequência \(f_n(t) = \sqrt{t^2 + 1/n}\) converge para \(|t|\) com \(d(f_n, |\cdot|) \le 1/\sqrt{n}\), que é 0,1 em \(n = 100\). A convergência nessa métrica é a convergência uniforme.

## A continuidade é preservada

Se cada \(f_n\) é contínua em \(x\) e \(f_n \to f\) uniformemente, então \(f\) é contínua em \(x\). Tome \(\varepsilon = 0,01\) e escolha \(n\) com \(d(f_n,f) < 0,003\). Em seguida, escolha \(\delta\) a partir da continuidade dessa \(f_n\). Os três erros somam no máximo 0,01. O limite \(|t|\) é contínuo, ainda que cada aproximante seja suave na origem.

## Trocando os limites

A convergência uniforme permite trocar dois limites: \(\lim_{t \to x} \lim_n f_n(t) = \lim_n \lim_{t \to x} f_n(t)\). A convergência pontual não permite. As funções \(t^n\) em \([0,1]\) convergem pontualmente para a função que é 0 abaixo de 1 e 1 em 1, e as duas ordens discordam no ponto extremo.

A uniformidade controla a função como um todo, e esse controle é o que a continuidade do limite exige.
