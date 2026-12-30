# Compensadores de avanço e atraso no domínio da frequência

Compensadores de avanço e atraso são filtros de primeira ordem usados para remodelar a resposta em frequência do laço sem adicionar estados da planta. Uma rede de avanço posiciona seu zero mais próximo da origem do que seu polo, adicionando avanço de fase em uma faixa e melhorando a margem de fase. Uma rede de atraso posiciona seu polo mais próximo da origem do que seu zero, adicionando ganho em baixa frequência para reduzir o erro em regime permanente, preservando a fase em alta frequência.

## Definição

Um compensador de avanço real tem $C(s)=K\frac{s+z}{s+p}$ com $0<z<p$. Seu polo está mais à esquerda do que seu zero. O avanço de fase máximo ocorre em $\omega_m=\sqrt{zp}$ e é igual a $\phi_{\max}=\arcsin((p-z)/(p+z))$, que está estritamente entre $0^\circ$ e $90^\circ$. Um compensador de atraso real tem $C(s)=K\frac{s+z}{s+p}$ com $0<p<z$, de modo que seu polo está mais próximo da origem. Seu ganho em baixa frequência é $C(0)=Kz/p$ e seu ganho em alta frequência é $K$. Uma rede de atraso introduz fase negativa na faixa de frequência entre o polo e o zero e normalmente é posicionada bem abaixo da frequência de cruzamento, de modo que sua penalidade de fase em alta frequência seja pequena.

## Avanço de fase máximo e frequência central

A fase de $s+z$ é positiva e a fase de $s+p$ é negativa para $s=j\omega$, com o zero adiantando e o polo atrasando. A diferença entre elas tem um pico positivo na média geométrica $\omega_m=\sqrt{zp}$. O valor de pico é $\phi_{\max}=\arcsin((p-z)/(p+z))$. Zero e polo amplamente separados aumentam tanto a fase de pico quanto a inclinação da transição de magnitude para a região de alta frequência, onde o ganho do compensador retorna em direção a $K$.

## Compensação de avanço no laço

O projetista adiciona fase de avanço próximo à frequência de cruzamento de ganho desejada para elevar a margem de fase sem reduzir demais o ganho em baixa frequência. Como um compensador de avanço tem ganho em alta frequência $K$ e ganho em baixa frequência $Kz/p<K$, ele atenua ligeiramente as baixas frequências enquanto seu ganho cresce ao longo da faixa de avanço. O efeito líquido é permitir uma frequência de cruzamento mais alta e uma resposta mais rápida, ao custo de amplificar o ruído de sensores em alta frequência e exigir maior autoridade do atuador.

## Ganho em baixa frequência do compensador de atraso

Para $0<p<z$, a função de transferência do compensador de atraso em corrente contínua é $C(0)=Kz/p$, que excede $K$ pela razão $z/p$. Seu ganho em baixa frequência em decibéis é $20\log_{10}(z/p)$. Em alta frequência o ganho se aproxima de $K$, de modo que, em relação à corrente contínua, a rede de atraso atenua as altas frequências. Os projetistas posicionam o polo e o zero do atraso bem abaixo da frequência de cruzamento, de modo que o atraso de fase ocorra em baixa frequência, onde o ganho do laço já é alto, enquanto o ganho aumentado em baixa frequência reduz o erro em regime permanente.

## Dedução

Escreva $C(j\omega)=\frac{z+j\omega}{p+j\omega}$ e observe que sua fase é $\arctan(\omega/z)-\arctan(\omega/p)$. Derive em relação a $\omega$ e iguale a derivada a zero: a condição resultante é $\omega^2=zp$, o que fornece a frequência central na média geométrica. Nessa frequência, a tangente da diferença de fase se simplifica para $(p-z)/(2\sqrt{pz})$ e o seno da fase é igual a $(p-z)/(p+z)$, produzindo a fórmula do arco-seno. Para a rede de atraso, a razão entre o ganho em corrente contínua e o ganho em alta frequência é $z/p$, obtida fazendo $s=0$ e tomando o limite quando $s\to\infty$.

## Exemplo resolvido

Para um compensador de avanço $C(s)=(s+1)/(s+5)$, o avanço de fase máximo é $\arcsin((5-1)/(5+1))=\arcsin(2/3)\approx41,81^\circ$, atingido em $\omega_m=\sqrt{1\times5}\approx2,24$ rad/s. Para um compensador de atraso $C(s)=(s+8)/(s+2)$ com o zero mais distante da origem do que o polo, o ganho em corrente contínua é $8/2=4$ e, em decibéis, é $20\log_{10}4\approx12,04$ dB.

## Contraexemplo

A fase de avanço não cresce indefinidamente ao afastar arbitrariamente o polo do zero. Quando $p/z\to\infty$, a razão $(p-z)/(p+z)=(p/z-1)/(p/z+1)$ tende a um e o ângulo de avanço máximo tende a $90^\circ$ por baixo. Uma única rede de avanço real nunca pode fornecer $90^\circ$ ou mais de avanço de fase, de modo que déficits de fase grandes exigem um projeto de avanço de ordem superior.

### Erro comum

Um erro comum é trocar as posições do zero e do polo das redes de avanço e atraso, transformando o avanço de fase desejado em atraso, ou vice-versa. Outro é posicionar um compensador de atraso próximo à frequência de cruzamento, onde sua fase negativa reduz a margem de fase, ainda que o erro em baixa frequência melhore. Lembre-se também de que a fórmula do ganho em corrente contínua de uma rede de atraso é $z/p$ para $0<p<z$, e não $p/z$.

## Conceitos relacionados

Esta aula se baseia em Margem de ganho, margem de fase e robustez e em Assíntotas de magnitude e fase de Bode. Ela prepara o caminho para Arquitetura e compromissos de sintonia do controle PID e para Atrasos de tempo e limitações de zeros no semiplano direito.
