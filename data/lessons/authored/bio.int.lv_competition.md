# Competição de Lotka-Volterra e exclusão competitiva

Quando duas espécies compartilham recursos limitantes, cada uma suprime o próprio crescimento com mais força do que suprime o da outra apenas sob combinações específicas de parâmetros. A competição de Lotka-Volterra captura isso com coeficientes de competição lineares em equações logísticas. A geometria das nulclinas fornece os critérios de coexistência e de exclusão competitiva e mostra por que uma espécie capaz de invadir uma monocultura residente a desloca.

## Hipóteses do modelo

Sejam $N_1,N_2\ge 0$ as densidades de duas espécies competidoras. Cada uma cresce logisticamente com capacidade de suporte $K_i>0$ e taxa intrínseca $r_i>0$. A competição interespecífica é medida por $\alpha_{12}\ge 0$ (efeito da espécie 2 sobre a espécie 1) e $\alpha_{21}\ge 0$ (efeito da espécie 1 sobre a espécie 2). As equações são $\dot N_1=r_1 N_1(1-(N_1+\alpha_{12}N_2)/K_1)$ e $\dot N_2=r_2 N_2(1-(N_2+\alpha_{21}N_1)/K_2)$.

## Dedução

### Equações da competição de Lotka-Volterra

O crescimento per capita da espécie 1 é $r_1(1-N_1/K_1-\alpha_{12}N_2/K_1)$. Igualando-o a zero, obtém-se a isóclina de crescimento nulo $N_1=K_1-\alpha_{12}N_2$, uma reta decrescente que une $(K_1,0)$ a $(0,K_1/\alpha_{12})$. A espécie 2 tem isóclina $N_2=K_2-\alpha_{21}N_1$ unindo $(0,K_2)$ a $(K_2/\alpha_{21},0)$. Sobre a isóclina da espécie 1, $\dot N_1=0$; abaixo e à esquerda dela a espécie 1 cresce, enquanto acima e à direita ela decresce. As isóclinas dividem o quadrante positivo em regiões de padrões de sinal para as duas taxas de crescimento.

## Nulclinas e critérios de coexistência

O equilíbrio de coexistência resolve $N_1+\alpha_{12}N_2=K_1$ e $\alpha_{21}N_1+N_2=K_2$. Resolvendo, obtém-se $N_1^*=\frac{K_1-\alpha_{12}K_2}{1-\alpha_{12}\alpha_{21}}$ e $N_2^*=\frac{K_2-\alpha_{21}K_1}{1-\alpha_{12}\alpha_{21}}$ quando $\alpha_{12}\alpha_{21}\ne 1$. A coexistência exige que ambos os numeradores sejam positivos, ou seja, $\frac{K_1}{K_2}>\alpha_{12}$ e $\frac{K_2}{K_1}>\alpha_{21}$. Quando ambas as espécies limitam a si mesmas mais do que limitam a outra, $\alpha_{12}<K_1/K_2$ e $\alpha_{21}<K_2/K_1$, as isóclinas se cruzam e o equilíbrio de coexistência é estável. Se uma espécie tem capacidade de suporte maior e efeito interespecífico fraco, a outra é excluída, dependendo da configuração das isóclinas.

## Exclusão competitiva e aptidão de invasão

A espécie 1 pode invadir uma população residente da espécie 2 em sua capacidade de suporte $N_2=K_2$ se sua taxa de crescimento per capita ali for positiva: $r_1(1-\alpha_{12}K_2/K_1)>0$, o que equivale a $\alpha_{12}K_2<K_1$. Simetricamente, a espécie 2 invade a espécie 1 residente se $\alpha_{21}K_1<K_2$. Se a espécie 1 pode invadir, mas a espécie 2 não pode, a espécie 2 é competitivamente excluída e a espécie 1 atinge $K_1$. Esse critério de invasão é mais robusto do que comparar apenas as capacidades de suporte, porque inclui os coeficientes de competição e o equilíbrio residente. O princípio da exclusão competitiva afirma que duas espécies competindo pelo mesmo único recurso limitante com trade-offs idênticos não podem coexistir indefinidamente.

## Exemplo resolvido

Tome $K_1=1000$, $K_2=800$, $\alpha_{12}=0.2$ e $\alpha_{21}=0.3$. O equilíbrio de coexistência é $N_1^*=\frac{1000-0.2\cdot 800}{1-0.2\cdot 0.3}=\frac{840}{0.94}\approx 893.62$ e $N_2^*=\frac{800-0.3\cdot 1000}{0.94}=\frac{500}{0.94}\approx 531.91$. Ambos são positivos. Com $r_1=0.4$, a taxa de crescimento de invasão da espécie 1 em $N_2=800$ é $0.4(1-0.2\cdot 800/1000)=0.4(1-0.16)=0.336>0$. Com $r_2=0.3$, a taxa de crescimento de invasão da espécie 2 em $N_1=1000$ é $0.3(1-0.3\cdot 1000/800)=0.3(1-0.375)=0.1875>0$. Ambas podem invadir, o que é consistente com a coexistência estável.

## Contraexemplo e limitações

A exclusão competitiva pode se inverter quando os recursos flutuam ou quando as espécies ocupam nichos diferentes não capturados por coeficientes constantes. O modelo também falha quando $\alpha_{12}\alpha_{21}=1$, pois as isóclinas são paralelas ou coincidentes e não existe equilíbrio interior único. Quando uma espécie está em densidade zero, sua taxa de crescimento per capita ainda é avaliada na densidade residente da outra espécie; o equilíbrio de fronteira pode ser estável e representa a exclusão. Por fim, a hipótese de isóclinas lineares ignora respostas funcionais não lineares e efeitos Allee.

### Erro comum

Os estudantes frequentemente afirmam que a espécie com maior $K$ sempre vence. No exemplo, $K_1>K_2$ e a espécie 1 tem o equilíbrio maior, mas com um $\alpha_{21}$ grande a espécie 2 poderia excluir a espécie 1 apesar da capacidade de suporte menor. Outro erro é tratar $\alpha_{12}K_2<K_1$ e $\alpha_{21}K_1<K_2$ como a condição de exclusão; essas desigualdades são exatamente a condição de coexistência e de invasão mútua.

## Conceitos relacionados

Esta aula se baseia no crescimento logístico e na geometria das nulclinas. Ela conduz à estabilidade pelo jacobiano da comunidade, ao limite de complexidade de May e a modelos de mutualismo.
