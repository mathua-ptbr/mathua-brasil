# Princípio do argumento e critério de estabilidade de Nyquist

O critério de Nyquist determina a estabilidade em malha fechada a partir da resposta em frequência em malha aberta, contando os envolvimentos do ponto crítico $-1$. Ele decorre do princípio do argumento aplicado a $1+L(s)$ ao redor do semiplano direito. O método lida com plantas instáveis em malha aberta e revela como ganho e fase, em conjunto, afetam a estabilidade em malha fechada.

## Definição

Seja $L(s)$ a função de transferência em malha aberta. O contorno de Nyquist percorre a fronteira do semiplano direito no sentido horário: sobe pelo eixo imaginário e segue por um semicírculo de raio grande através do semiplano direito, de $+i\infty$ até $-i\infty$. Seja $P$ o número de polos em malha aberta no semiplano direito e seja $N$ o número de envolvimentos no sentido horário do ponto crítico $-1$ pelo contorno mapeado $L(s)$. Então o número de polos em malha fechada no semiplano direito é $Z=P+N$. O sistema em malha fechada é estável exatamente quando $Z=0$, isto é, $N=-P$. Se $L$ é estável em malha aberta, a estabilidade exige zero envolvimentos líquidos de $-1$.

## Contagem de envolvimentos e contagem de polos em malha fechada

A identidade $Z=P+N$ decorre do princípio do argumento. Para um sistema estável em malha aberta $P=0$, um projeto estável em malha fechada deve ter $N=0$, o que significa que o diagrama de Nyquist não envolve $-1$ nem apresenta enrolamento líquido não compensado ao seu redor. Por outro lado, um envolvimento no sentido horário adiciona um polo em malha fechada no semiplano direito, enquanto um envolvimento no sentido anti-horário remove um. Se a contagem desejada em malha fechada é $Z$, a contagem no sentido horário necessária é $N=Z-P$.

## Polos em malha aberta no semiplano direito

Quando a planta é instável em malha aberta, $P>0$ e a estabilidade exige $P$ envolvimentos no sentido anti-horário de $-1$, de modo que $N=-P$ na convenção de sentido horário positivo. Para a planta simples $L(s)=K/(s-p)$ com um polo instável $p>0$, o polinômio característico em malha fechada é $s-p+K$. Sua raiz é $s=p-K$, então o laço é estável exatamente quando $K>p$. No limiar $K=p$, o polo em malha fechada atinge o eixo imaginário na origem.

## Ganho crítico e interpretação gráfica

Aumentar o ganho escala o diagrama de Nyquist em torno da origem sem alterar sua forma. A estabilidade é perdida ou ganha quando um ponto do lugar geométrico cruza $-1$. Para um laço com um polo instável, aumentar o ganho desloca o diagrama para fora até que ele envolva $-1$ no sentido anti-horário necessário para estabilizar a malha fechada. Para um laço com polos em malha aberta sobre o eixo imaginário, o contorno é indentado ao redor desses polos e os arcos infinitesimais resultantes contribuem com transições de fase fixas.

## Dedução

Considere $F(s)=1+L(s)$, cujos zeros são os polos em malha fechada e cujos polos são os polos em malha aberta. Ao longo de um contorno fechado simples no sentido horário que envolve o semiplano direito, o princípio do argumento fornece a variação total de fase de $F$ como $2\pi(P-Z)$ para o percurso no sentido horário, o que é igual a $-2\pi$ vezes o número de enrolamento no sentido horário de $F$ em torno de zero. Como $F-1=L$, o enrolamento de $F$ em torno de zero é igual ao enrolamento de $L$ em torno de $-1$. Assim, $P-Z=N$, logo $Z=P+N$. Impor $Z=0$ fornece a condição de estabilidade, e substituir um laço paramétrico como $K/(s-p)$ verifica o sinal por cálculo direto das raízes.

## Exemplo resolvido

Se um sistema em malha aberta tem $P=2$ polos no semiplano direito e o projetista deseja uma malha fechada estável com $Z=0$, a contagem de envolvimentos no sentido horário necessária é $N=Z-P=0-2=-2$, ou seja, dois envolvimentos líquidos no sentido anti-horário de $-1$. Se um diagrama medido tem $P=1$ e $N=-1$, então $Z=1+(-1)=0$ e a malha fechada é estável. Para $L(s)=K/(s-5)$ com um polo instável, o ganho crítico em que o polo em malha fechada atinge o eixo imaginário é $K=5$.

## Contraexemplo

Tome a função de transferência em malha aberta $L(s)=2/(s-1)$, que tem um polo no semiplano direito, logo $P=1$. O polinômio característico em malha fechada é $s-1+2=s+1$, com raiz em $-1$, então a malha fechada é estável com $Z=0$. O diagrama de Nyquist de $L$ envolve $-1$ uma vez no sentido anti-horário, então sua contagem no sentido horário é $N=-1$ e $Z=P+N=1-1=0$. Um estudante que desconsidera a convenção de sinal e escreve $Z=P-N$ preveria dois polos instáveis em malha fechada, contradizendo a raiz característica real.

### Erro comum

O erro mais comum é errar o sinal de $N$ ao contar envolvimentos no sentido anti-horário como positivos enquanto se usa a fórmula $Z=P+N$. Sempre declare qual sentido é positivo e lembre-se de que o contorno de Nyquist é percorrido no sentido horário ao redor do semiplano direito. Outro erro é esquecer de contar os polos em malha aberta sobre o eixo imaginário ou de indentar o contorno ao redor deles, o que altera a contagem de envolvimentos relevante.

## Conceitos relacionados

Esta aula se apoia em Assíntotas de magnitude e fase de Bode e no critério algébrico de estabilidade de Routh-Hurwitz. Ela prepara Margem de ganho, margem de fase e robustez e Compensadores de avanço e atraso no domínio da frequência.
