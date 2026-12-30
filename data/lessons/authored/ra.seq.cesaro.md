# Soma de Cesàro

A soma de Cesàro atribui um valor a algumas séries divergentes calculando a média de suas somas parciais. Ela estende a soma comum sem contradizê-la.

## Média das somas parciais

Seja \(s_n\) as somas parciais de uma série. As médias de Cesàro são \(\sigma_n = (s_0 + s_1 + \dots + s_n)/(n+1)\). Para a série de Grandi \(1 - 1 + 1 - 1 + \dots\), as somas parciais alternam entre 1 e 0, e as médias tendem a \(1/2\). A série recebe o valor \(1/2\).

## Regularidade

Se uma série converge para \(s\), suas médias de Cesàro também convergem para \(s\). Tome \(1/2 + 1/4 + 1/8 + \dots\), cujas somas parciais são \(1 - 2^{-n}\). A média das primeiras \(n\) somas parciais é \(1 - (1 - 2^{-n})/n\), que tende a 1. Calcular a média nunca altera uma soma convergente.

## Séries divergentes tornadas somáveis

Algumas séries divergentes tornam-se somáveis. Onde a soma de Abel também se aplica, os dois valores coincidem. A série de Fourier de uma função com salto converge, no sentido de Cesàro, no ponto do salto, para o ponto médio dos dois limites laterais. O teorema de Fejér é exatamente essa afirmação para funções contínuas.

A soma de Cesàro substitui um limite de termos por um limite de médias, e a média costuma ser o objeto mais estável.
