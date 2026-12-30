# Assíntotas de magnitude e fase de Bode

Os diagramas de Bode exibem a magnitude logarítmica e a fase de uma resposta em frequência em eixos de frequência linear ou logarítmica. Assíntotas retilíneas e frequências de canto fornecem estimativas rápidas e revelam a ordem do filtro e as margens de estabilidade. As fórmulas exatas de primeira ordem fornecem os fatores de correção próximos a cada canto.

## Definição

Para uma função de transferência $H(s)$, a magnitude de Bode é $|H(j\omega)|$ expressa em decibéis como $20\log_{10}|H(j\omega)|$ e a fase de Bode é $\arg H(j\omega)$ em graus, ambas representadas em função de $\omega$ em um eixo logarítmico. Um fator de polo real $(1+s/\omega_c)^{-1}$ contribui com 0 dB assintoticamente abaixo de $\omega_c$ e $-20$ dB por década acima dele, com magnitude exata $1/\sqrt{1+(\omega/\omega_c)^2}$ e fase $-\arctan(\omega/\omega_c)$. Um zero contribui com o fator de magnitude recíproco e fase positiva. Um ganho constante $K$ contribui com $20\log_{10}K$ dB em todas as frequências.

## Magnitude exata de primeira ordem em decibéis

Para $H(s)=K/(1+s/\omega_c)$ a magnitude exata em $\omega=r\omega_c$ é $K/\sqrt{1+r^2}$. Convertendo para decibéis obtém-se $20\log_{10}K-10\log_{10}(1+r^2)$. Em $r=1$ isso é 3,01 dB abaixo do nível de baixa frequência, e em $r=2$ o fator é $1/\sqrt5\approx0,4472$, que está cerca de 6,99 dB abaixo do valor em corrente contínua.

## Assíntota retilínea de alta frequência

Para $r\ge1$ a assíntota retilínea substitui $1/\sqrt{1+r^2}$ por $1/r$. Em decibéis a magnitude assintótica é $20\log_{10}(K/r)$. No canto $r=1$ a assíntota prevê correção de 0 dB em relação à corrente contínua, enquanto a resposta exata é 3,01 dB menor. Em $r=4$ a assíntota está a cerca de 0,26 dB do valor exato, pois o termo do denominador domina o 1.

## Transição de fase no canto

A fase de um fator de polo real é $-\arctan(\omega/\omega_c)$. Na frequência de canto ela é igual a $-45^\circ$; uma década abaixo é cerca de $-5,7^\circ$ e uma década acima é cerca de $-84,3^\circ$. A transição de $0^\circ$ para $-90^\circ$ se distribui ao longo de aproximadamente duas décadas, de modo que esboços de fase em linha reta devem conectar esses pontos em vez de saltar abruptamente no canto.

## Dedução

Escreva a resposta em frequência na forma polar $H(j\omega)=|H|e^{j\phi}$. Para um produto de fatores, a magnitude logarítmica se soma: $20\log_{10}|H_1H_2|=20\log_{10}|H_1|+20\log_{10}|H_2|$ e as fases se somam. Para um único polo real, $|1+j\omega/\omega_c|=\sqrt{1+(\omega/\omega_c)^2}$ e $\arg(1+j\omega/\omega_c)=\arctan(\omega/\omega_c)$, de modo que o fator inverso tem o negativo dessa fase. Tomar o logaritmo converte a fórmula do produto em inclinações assintóticas aditivas e torna as frequências de canto visíveis como quebras de inclinação.

## Exemplo resolvido

Para $H(s)=20/(1+s/\omega_c)$ em $\omega=2\omega_c$, a magnitude exata é $20/\sqrt{1+4}=20/\sqrt5\approx8,944$, o que dá $20\log_{10}(8,944)\approx19,03$ dB. Em $\omega=4\omega_c$ a assíntota de alta frequência dá $20/4=5$, correspondendo a $20\log_{10}5\approx13,98$ dB. Para uma frequência de canto $f_c=10$ Hz, a fase em $f=10$ Hz é $-\arctan(1)=-45,00^\circ$.

## Contraexemplo

Usar a magnitude assintótica na frequência de canto como se fosse exata prevê o mesmo valor em dB que em corrente contínua, mas a resposta verdadeira em $\omega=\omega_c$ é $1/\sqrt2$ vezes o valor em corrente contínua, uma queda de $20\log_{10}\sqrt2\approx3,01$ dB. Para uma cascata de vários polos coincidentes o erro no canto cresce proporcionalmente, de modo que estimativas na frequência de canto devem incluir a correção de 3,01 dB por polo para leituras precisas de margem de ganho.

### Erro comum

Os erros usuais são tratar o eixo de frequência como linear, somar inclinações na direção errada para polos versus zeros e esquecer o fator 20 em vez de 10 para decibéis de magnitude. Outro é aplicar um valor assintótico de canto sem a correção de 3 dB e confundir uma avanço de fase de um zero no semiplano esquerdo com a defasagem de um zero no semiplano direito.

## Conceitos relacionados

Esta aula se baseia em Polos, zeros e resposta em frequência geométrica. Ela prepara Margem de ganho, margem de fase e robustez, diagramas de Arg e fase para estabilidade de Nyquist e compensadores de avanço e atraso no domínio da frequência.
