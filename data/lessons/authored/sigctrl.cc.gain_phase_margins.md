# Margem de ganho, margem de fase e robustez

As margens de ganho e de fase medem o quão distante um laço de realimentação está da fronteira de estabilidade nas frequências de cruzamento de ganho e de fase. Elas resumem a robustez a variações de ganho, atrasos de tempo e incertezas de modelo. Margens positivas são indicadores necessários para laços estáveis típicos, enquanto a margem de atraso converte a margem de fase em uma tolerância a atraso de tempo.

## Definição

Para uma função de transferência de malha aberta $L(s)$ com comportamento de malha fechada estável, a frequência de cruzamento de ganho $\omega_{gc}$ satisfaz $|L(j\omega_{gc})|=1$ e a frequência de cruzamento de fase $\omega_{pc}$ satisfaz $\angle L(j\omega_{pc})=-180^\circ$ módulo $360^\circ$. A margem de fase é $\mathrm{PM}=180^\circ+\angle L(j\omega_{gc})$ avaliada no ramo contínuo da fase. A margem de ganho é $\mathrm{GM}=-20\log_{10}|L(j\omega_{pc})|$ em decibéis. Quando a margem de fase é medida em radianos, a margem de atraso é $\tau_{\max}=\mathrm{PM}_{\mathrm{rad}}/\omega_{gc}$. Margens de ganho e de fase positivas geralmente indicam que o laço nominal é estável e tem espaço para um aumento modesto de ganho ou defasagem de fase.

## Margem de fase a partir da frequência de cruzamento

Para $L(s)=K/[s(s+a)]$ com $a>0$, a fase em um cruzamento de ganho $\omega_c$ ajustado pelo ganho $K$ é $-90^\circ-\arctan(\omega_c/a)$. A margem de fase é, portanto, $90^\circ-\arctan(\omega_c/a)$. Aumentar a frequência de cruzamento em relação ao polo da planta reduz a margem de fase; em $\omega_c=a$ a margem de fase é $45^\circ$.

## Margem de ganho a partir do módulo no cruzamento de fase

Na frequência de cruzamento de fase, a fase do laço é $-180^\circ$, de modo que o sinal de realimentação retorna em fase com o erro e qualquer módulo do laço acima de um amplifica a oscilação. Se o módulo nesse ponto for $m$ em unidades lineares, a margem de ganho em dB é $-20\log_{10}m$. Um módulo de 0,25 fornece 12,04 dB de margem de ganho; um módulo de um fornece zero decibel e estabilidade marginal.

## Margem de atraso e robustez de fase

Um atraso de tempo puro adiciona defasagem de fase $\omega T_d$ radianos na frequência $\omega$. No cruzamento de ganho, o laço perde estabilidade quando essa defasagem adicionada iguala a margem de fase existente em radianos. Assim, o atraso adicional máximo é $\tau_{\max}=\mathrm{PM}_{\mathrm{rad}}/\omega_{gc}$. Uma frequência de cruzamento maior faz com que a mesma margem de fase corresponda a um atraso admissível menor, razão pela qual laços rápidos de alta largura de banda costumam ser mais sensíveis a atraso.

## Dedução

A equação característica de malha fechada é $1+L(j\omega)=0$. Cruzar a fronteira de estabilidade ocorre quando $L(j\omega)=-1$, ou seja, módulo um e fase $-180^\circ$. No cruzamento de ganho $|L|=1$, a distância em fase até a fronteira de $-180^\circ$ é a margem de fase $180^\circ+\angle L$. No cruzamento de fase, a quantidade de escala de ganho necessária para elevar ou baixar $|L|$ até um é medida em decibéis por $-20\log_{10}|L|$. Um atraso multiplica $L(j\omega)$ por $e^{-j\omega T_d}$, adicionando defasagem de fase linear $\omega T_d$; igualar isso à margem de fase fornece a margem de atraso.

## Exemplo resolvido

Para $L(s)=K/[s(s+4)]$ ajustado de modo que o cruzamento de ganho seja $\omega_c=4$ rad/s, a margem de fase é $90^\circ-\arctan(4/4)=90^\circ-45^\circ=45,00^\circ$. Se no cruzamento de fase o módulo do laço for 25 por cento da unidade, a margem de ganho é $-20\log_{10}(0,25)=20\log_{10}4\approx12,04$ dB. Com margem de fase $30^\circ$ em $\omega_c=2$ rad/s, a margem de atraso é $(30\pi/180)/2=(\pi/6)/2\approx0,26$ s.

## Contraexemplo

Margem de fase positiva no cruzamento nominal não garante robustez a atraso arbitrário. Um laço com margem de fase $30^\circ$ em $\omega_c=2$ rad/s é nominalmente estável, mas um atraso de tempo maior que $\tau_{\max}\approx0,262$ s adiciona mais de $30^\circ$ de defasagem de fase no cruzamento e leva o laço através da fronteira de estabilidade. As margens medem a robustez em uma vizinhança finita, não a imunidade a grandes atrasos não modelados ou ressonâncias não modeladas.

### Erro comum

Erros frequentes incluem esquecer o sinal de menos na definição da margem de ganho, reportar o módulo do laço em dB em vez do seu negativo e adicionar um atraso em milissegundos sem converter para segundos. Ao calcular a margem de fase, lembre-se de desdobrar o ângulo de fase para que ele permaneça contínuo nos pontos de descontinuidade; caso contrário, uma fase ligeiramente abaixo de zero pode ser lida erroneamente como próxima de $360^\circ$.

## Conceitos relacionados

Esta aula se baseia em Realimentação de malha fechada, sensibilidade e rejeição a distúrbios e em Assíntotas de magnitude e fase de Bode. Ela prepara para Compensadores de avanço e atraso no domínio da frequência, Arquitetura de controle PID e compromissos de sintonia e Atrasos de tempo e limitações de zeros no semiplano direito.
