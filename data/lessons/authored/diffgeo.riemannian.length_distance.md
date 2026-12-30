# Comprimento e distância

O comprimento é a integral da velocidade, e a distância riemanniana é o ínfimo dos comprimentos das curvas. Essa distância torna cada variedade riemanniana conexa um espaço métrico com a topologia da variedade.

## Definição

Para uma curva suave por partes $\gamma:[a,b]\to(M,g)$, seu comprimento é
$$L_g(\gamma)=\int_a^b\sqrt{g_{\gamma(t)}(\gamma'(t),\gamma'(t))}\,dt.$$
Para $p,q\in M$ na mesma componente conexa,
$$d_g(p,q)=\inf\{L_g(\gamma):\gamma(a)=p,\ \gamma(b)=q\},$$
onde o ínfimo é tomado sobre curvas suaves por partes. Se $M$ é desconexa, a distância entre componentes diferentes é infinita. O comprimento é invariante sob reparametrização suave. Uma curva é um segmento geodésico se é localmente minimizante e tem velocidade constante em parâmetro afim.

## Teorema e demonstração

**Teorema.** Em uma variedade riemanniana conexa $(M,g)$, $d_g$ é uma métrica: é não negativa, $d_g(p,q)=0$ se e somente se $p=q$, simétrica e satisfaz a desigualdade triangular. Sua topologia coincide com a topologia da variedade. Em uma variedade compacta, $(M,d_g)$ é completa e limitada, e a distância local em uma carta é equivalente à distância euclidiana em sub-bolas compactas.

**Esboço da demonstração.** A positividade decorre do fato de que uma curva suave que une pontos distintos tem velocidade não nula em um subintervalo, enquanto a curva constante fornece $d_g(p,p)=0$. Inverter a parametrização preserva a integral da velocidade, o que dá a simetria. Concatenar curvas de $p$ a $q$ e de $q$ a $r$ torna o comprimento aditivo, e tomar ínfimos fornece a desigualdade triangular. A continuidade e a positividade definida de $g$ limitam as velocidades entre constantes positivas em uma bola coordenada compacta, o que dá a comparação local com a distância euclidiana. A compacidade fornece uma cobertura finita por tais bolas e a completude.

## Exemplo resolvido

No plano euclidiano, o segmento de $(0,0)$ a $(3,4)$ tem
$$L=\int_0^1\sqrt{3^2+4^2}\,dt=5.$$
A desigualdade triangular mostra que nenhuma curva mais curta une esses extremos. Em uma circunferência de comprimento 10, se um arco orientado entre dois pontos tem comprimento 7, o outro tem comprimento 3, de modo que a distância riemanniana é $\min(7,3)=3$.

## Contraexemplo

No plano perfurado $\mathbb R^2\setminus\{0\}$, os pontos $(-1,0)$ e $(1,0)$ têm distância 2, pois as curvas que evitam a origem têm comprimentos que se aproximam de 2 por valores maiores. Nenhuma curva no plano perfurado atinge comprimento 2, logo uma curva mais curta pode não existir. Além disso, a bola fechada em torno de $(1,0)$ de raio 2 é limitada e fechada, mas não é compacta, pois a sequência de Cauchy $(1/n,0)$ não tem limite no plano perfurado.

## Erros comuns

A distância riemanniana nem sempre é atingida por uma geodésica minimizante; o teorema de Hopf-Rinow garante isso em variedades completas, mas não em modelos incompletos como o plano perfurado. O comprimento também não é o comprimento de uma reta coordenada em uma carta arbitrária; o integrando da métrica importa.

## Conceitos relacionados

Baseia-se em métricas riemannianas e comprimento de arco. Conduz a geodésicas, completude métrica e Hopf-Rinow.
