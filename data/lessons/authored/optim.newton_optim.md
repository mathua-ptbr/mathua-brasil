# Método de Newton para minimização

O método de Newton para minimização resolve a equação de estacionariedade linearizando o gradiente. Cada passo multiplica o inverso da matriz hessiana pelo gradiente e subtrai, o que é a mesma fórmula de um passo de Newton para encontrar raízes aplicada ao gradiente. Próximo de um mínimo com curvatura positiva, a convergência é quadrática; longe dele, o método pode falhar.

## Dando um passo de Newton

Calcule o gradiente e a matriz hessiana no ponto atual, resolva o sistema linear cuja matriz é a hessiana e cujo lado direito é o gradiente, e então subtraia a solução do ponto. Resolver em vez de inverter é mais barato e mais preciso. O passo é o minimizador do modelo quadrático local, que é a leitura geométrica da álgebra.

## Testando a convergência

Para uma função quadrática, um passo de Newton atinge o minimizador exato, de modo que um gradiente remanescente não nulo indica um erro na hessiana ou na resolução do sistema. Para uma função suave geral, a norma do gradiente deve cair muito rapidamente perto da solução. Um passo que aumenta o objetivo sinaliza que o ponto atual está fora da região em que o modelo quadrático é confiável.

## Comparando com a descida do gradiente

A descida do gradiente usa um passo escalar e ignora a curvatura, enquanto Newton usa a matriz de curvatura completa e reescala o espaço. Em uma função quadrática mal condicionada, Newton é exato em um passo e a descida do gradiente é lenta. O custo está em montar e fatorar a hessiana, razão pela qual problemas grandes usam aproximações em vez disso.

O método de Newton é a referência para convergência local rápida. Seu passo, seus modos de falha e seu custo vêm todos do modelo quadrático local escrito com a hessiana.
