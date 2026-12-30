# Histerese e surtos ecológicos multiestáveis

O sistema da lagarta do broto do abeto acopla o crescimento logístico de um inseto florestal à predação por aves, que satura em alta densidade da lagarta. Como o termo de predação é sigmoidal, o sistema pode ter dois equilíbrios estáveis: um refúgio de baixa densidade e um surto de alta densidade. Mudanças nas condições da floresta podem deslocar o sistema através de uma dobra e produzir histerese, em que o surto persiste até que as condições melhorem bem além do limiar que o desencadeou.

## Hipóteses do modelo

Seja $N$ a densidade da lagarta e modele $\frac{dN}{dt}=rN\left(1-\frac{N}{K}\right)-\frac{SN^2}{B^2+N^2}$, em que $r>0$ é a taxa de crescimento do inseto, $K>0$ é a capacidade de suporte da folhagem, $S>0$ é a taxa máxima de predação pelas aves e $B>0$ é a densidade de meia saturação. As aves respondem rapidamente em relação à dinâmica da lagarta; não se inclui dispersão espacial nem estrutura etária.

## Modelo da lagarta do broto do abeto com predação por aves

A função de crescimento líquido é $g(N)=rN(1-N/K)-S N^2/(B^2+N^2)$. O primeiro termo é o recrutamento logístico e o segundo é uma perda por predação do tipo III, que é pequena quando $N\ll B$ e se aproxima de $S$ quando $N\gg B$. O crescimento líquido per capita é $g(N)/N = r(1-N/K)-SN/(B^2+N^2)$. A fração da predação em relação ao seu máximo é $N^2/(B^2+N^2)$, que é igual a um meio em $N=B$. Em $N=0$ o crescimento é nulo; densidades positivas pequenas crescem à taxa per capita $r$ se a predação for desprezível, o que corresponde ao refúgio da lagarta.

## Bistabilidade e ciclos de histerese

Dependendo dos parâmetros, $g(N)=0$ pode ter três raízes positivas: um refúgio estável de baixa densidade $N_L$, um limiar instável $N_M$ e um surto estável de alta densidade $N_H$. As raízes estáveis têm $g'(N)<0$ e o limiar tem $g'(N)>0$. À medida que a capacidade de suporte da floresta $K$ aumenta, o refúgio e o limiar se aproximam e se aniquilam em uma bifurcação sela-nó, após a qual a população salta para o estado de surto. Se $K$ então diminui, o ramo de surto persiste além do gatilho original até que uma segunda dobra o elimine. Essa dependência da história é a histerese: o estado não é uma função unívoca das condições atuais da floresta.

## Dedução

### Limiar de surto e relaxação para o refúgio

A raiz intermediária instável é o limiar de surto. Para densidades abaixo dele, a população relaxa em direção ao refúgio; acima dele, a população cresce em direção ao equilíbrio de surto. Linearizando perto de uma raiz estável $N^*$, obtém-se a taxa de decaimento $\lambda = g'(N^*)$. Como $g'(N_L)$ é negativa, pequenas perturbações abaixo do limiar decaem à taxa $|g'(N_L)|$. O tempo de relaxação cresce à medida que o limiar é aproximado por baixo, porque as raízes estável e instável se aproximam uma da outra na dobra. A saturação da predação é o mecanismo que torna o limiar possível: sem o termo sigmoidal, o crescimento logístico tem apenas um equilíbrio positivo.

## Exemplo resolvido

Tome $r=0.5$, $K=1200$, $S=100$ e $B=50$. Em $N=400$, o recrutamento logístico é $0.5\cdot 400\cdot(1-400/1200)=0.5\cdot 400\cdot(2/3)=133.33$, enquanto a predação é $100\cdot 160000/(2500+160000)=98.46$, logo $dN/dt=34.87>0$ e a população aumenta em direção a um estado de surto. Em $N=80$, o recrutamento é $0.5\cdot 80\cdot(1-80/1200)=37.33$, enquanto a predação é $100\cdot 6400/(2500+6400)=45.71$, logo $dN/dt=-8.38$ e a população decresce em direção a um refúgio. Os dois sinais mostram que existe um limiar entre 80 e 400. Em $N=B=50$, a fração de predação é $50^2/(50^2+50^2)=0.5$.

## Contraexemplo e limitações

A histerese exige uma dobra em ambas as direções; um modelo com um único equilíbrio estável não pode exibi-la. Se a predação pelas aves for substituída por um termo linear proporcional a $N$, a equação se reduz ao crescimento logístico com capacidade de suporte deslocada, de modo que não surge bistabilidade refúgio-surto. Além disso, se $B$ for grande em relação a $K$, a predação é fraca em toda a faixa relevante e a raiz instável desaparece. Por fim, o modelo determinístico simples ignora a sincronia espacial, que pode suavizar um salto local, mas não elimina a estrutura de dobra subjacente.

### Erro comum

Os estudantes frequentemente chamam o equilíbrio intermediário de limiar estável e preveem que uma população próxima a ele permaneça ali. Ele é instável: perturbações ou caem para o refúgio ou sobem para o surto. Outro erro é tratar os valores de dobra de $K$ como iguais para o salto ascendente e o descendente; a histerese significa que os dois limiares diferem. Por fim, podem confundir $S$ com a taxa de predação na densidade $N$; $S$ é apenas o máximo limite quando $N\to\infty$.

## Conceitos relacionados

Esta aula se baseia na equação logística e em bifurcações de colheita. Ela se conecta a limiares de Allee e à teoria de bifurcações para mapas e fluxos unidimensionais.
