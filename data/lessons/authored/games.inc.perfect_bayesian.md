# Equilíbrio bayesiano perfeito e atualização de crenças

O equilíbrio bayesiano perfeito combina racionalidade sequencial com crenças consistentes com Bayes em cada conjunto de informação alcançado com probabilidade positiva. É o conceito de solução padrão para jogos dinâmicos com informação incompleta, como jogos de sinalização. Conjuntos de informação fora do caminho exigem restrições adicionais de crenças, pois a regra de Bayes não determina as crenças nesses casos.

## Regra de Bayes e crenças a posteriori

Suponha que um sinal seja enviado por $h$ tipos altos e $l$ tipos baixos em uma população. A probabilidade a posteriori de que um emissor seja do tipo alto é
$$\Pr(H\mid\text{sinal})=\frac{h}{h+l}.$$
Por exemplo, se 60 tipos altos e 140 tipos baixos enviam o sinal, a posteriori é $60/(60+140)=30$ por cento. Em geral, a regra de Bayes multiplica as probabilidades a priori pelas verossimilhanças e normaliza pela probabilidade total do sinal. Quando a priori não é dada diretamente como contagens, converta as frequências conjuntas para o mesmo denominador antes de dividir.

## Racionalidade sequencial dadas as crenças

Em um conjunto de informação em que o receptor acredita que o emissor é do tipo alto com probabilidade $p$ por cento, uma ação que paga $a$ contra o tipo alto e $b$ contra o tipo baixo tem pagamento esperado
$$E=\frac{p}{100}a+\left(1-\frac{p}{100}\right)b.$$
Por exemplo, com $p=70$, $a=120$ e $b=30$, o pagamento esperado é $0,7(120)+0,3(30)=93$. O receptor escolhe a ação com o maior pagamento esperado sob essas crenças, e a crença deve corresponder à estratégia do emissor via regra de Bayes sempre que o conjunto de informação for alcançado no caminho.

## Crenças fora do caminho e limiares de racionalidade sequencial

Para a ação $A$ que paga $A_H$ contra o tipo alto e $A_L$ contra o tipo baixo, e a ação $B$ que paga $B_H,B_L$, a racionalidade sequencial escolhe $A$ quando
$$p(A_H-B_H)+(1-p)(A_L-B_L)\ge0.$$
Quando $A$ é melhor contra o tipo alto e $B$ é melhor contra o tipo baixo, a menor crença $p$ que sustenta $A$ é
$$p^*=\frac{100(B_L-A_L)}{(A_H-B_H)+(B_L-A_L)}.$$
Por exemplo, com $A_H=160$, $A_L=40$, $B_H=90$, $B_L=100$, o limiar é $100(60)/(70+60)=46,15$ por cento. Em um conjunto de informação fora do caminho, qualquer crença em $[0,1]$ é permitida pela regra de Bayes, de modo que um EBP pode selecionar ações diferentes escolhendo crenças que as sustentem.

## Definição

Um equilíbrio bayesiano perfeito de um jogo finito em forma extensiva com informação incompleta consiste em um perfil de estratégias $\sigma$ e um sistema de crenças $\mu$ que satisfazem duas condições. Racionalidade sequencial: em cada conjunto de informação, a ação de cada jogador maximiza o pagamento esperado dadas as crenças $\mu$ e as estratégias dos oponentes. Consistência com Bayes: em cada conjunto de informação alcançado com probabilidade positiva, $\mu$ é obtida da priori e do perfil de estratégias pela regra de Bayes. Em conjuntos de informação com probabilidade zero, $\mu$ é irrestrita, exceto por ser uma distribuição de probabilidade, embora refinamentos possam impor restrições adicionais.

## Dedução

Seja um conjunto de informação $I$ alcançado com probabilidade positiva sob $\sigma$. Para cada nó $x\in I$ no suporte da mistura do emissor, a regra de Bayes dá
$$\mu(x\mid I)=\frac{\Pr(x\mid\sigma)}{\sum_{y\in I}\Pr(y\mid\sigma)},$$
onde $\Pr(x\mid\sigma)$ é o produto das probabilidades das ações do emissor e da priori ao longo do caminho até $x$. Essa é exatamente a fórmula de contagem $h/(h+l)$ quando todos os caminhos para os dois tipos têm o mesmo peso a priori. Dado $\mu$, o receptor compara os pagamentos esperados das ações somando $\mu(x)u(\text{ação},x)$ sobre os nós em $I$; a racionalidade sequencial exige que a ação escolhida maximize essa soma. Combinar esses dois passos em cada conjunto de informação define um EBP.

## Exemplo resolvido

Um emissor é do tipo alto com probabilidade a priori de 50 por cento. Os tipos altos sempre enviam o sinal S, enquanto os tipos baixos enviam S com probabilidade 20 por cento. A probabilidade conjunta de S é $0,5(1)+0,5(0,2)=0,6$, da qual o tipo alto contribui com 0,5, então a probabilidade a posteriori de ser do tipo alto é $0,5/0,6=5/6\approx83,33$ por cento. Se a ação do receptor paga 120 contra o tipo alto e 30 contra o tipo baixo, seu pagamento esperado é $(5/6)(120)+(1/6)(30)=105$. Escolher essa ação é sequencialmente racional no conjunto de informação após S.

## Contraexemplo

Um perfil de estratégias com ações sequencialmente racionais, mas crenças inconsistentes, não é um EBP. Suponha que os tipos altos enviem S com probabilidade 1 e os tipos baixos enviem S com probabilidade 1, mas o receptor após S acredite que o emissor é do tipo alto com probabilidade 90 por cento, embora a priori seja 50 por cento. Como S está no caminho, a regra de Bayes força a posteriori a ser igual à priori de 50 por cento, então a crença de 90 por cento viola a consistência com Bayes. Da mesma forma, uma ação em um nó fora do caminho deve ser ótima para alguma crença, não para uma crença arbitrária sem relação com os pagamentos.

### Erro comum

Os estudantes frequentemente atualizam crenças multiplicando apenas a priori e a verossimilhança sem normalizar, ou esquecem que as crenças em conjuntos de informação não alcançados podem ser escolhidas, mas ainda devem tornar ótima a ação prescrita. Verifique também que as melhores respostas do receptor e do emissor usam as mesmas crenças de equilíbrio.

## Conceitos relacionados

Esta aula se baseia em Jogos de sinalização e educação de Spence e Equilíbrio de Nash perfeito em subjogos. Ela fornece a base para Equilíbrios de sinalização separadores, agregadores e híbridos, Conversa fiada e partições de Crawford-Sobel e Construção de reputação sob informação incompleta.
